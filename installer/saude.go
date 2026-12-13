package installer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type StatusSaude string

const (
	SaudeOk    StatusSaude = "ok"
	SaudeAviso StatusSaude = "warning"
	SaudeFalha StatusSaude = "failure"
)

type ItemSaude struct {
	Secao    string      `json:"section"`
	Nome     string      `json:"name"`
	Status   StatusSaude `json:"status"`
	Detalhe  string      `json:"detail,omitempty"`
	Sugestao string      `json:"suggestion,omitempty"`
}

type RelatorioSaude struct {
	Data   string      `json:"date"`
	Itens  []ItemSaude `json:"items"`
	Ok     int         `json:"ok"`
	Avisos int         `json:"warnings"`
	Falhas int         `json:"failures"`
}

type containerSaude struct {
	nome   string
	estado string
	status string
}

type coletor struct {
	secao string
	itens []ItemSaude
}

const (
	percentualDiscoCritico = 5.0
	percentualDiscoAviso   = 15.0
	urlIPPublico           = "https://api.ipify.org"
	portaScrutiny          = 8090
)

var (
	reInterpolacao = regexp.MustCompile(`(\$+)\{([A-Za-z_]\w*)\}`)
	rePortaTCP     = regexp.MustCompile(`^\s*-\s*"?(?:[\d.]+:)?(\d+):\d+(?:/(\w+))?"?\s*$`)
)

func (c *coletor) abrir(secao string) { c.secao = secao }

func (c *coletor) adicionar(status StatusSaude, nome, detalhe, sugestao string) {
	c.itens = append(c.itens, ItemSaude{c.secao, nome, status, detalhe, sugestao})
}

func (c *coletor) ok(nome, detalhe string) { c.adicionar(SaudeOk, nome, detalhe, "") }

func (c *coletor) aviso(nome, detalhe, sugestao string) {
	c.adicionar(SaudeAviso, nome, detalhe, sugestao)
}

func (c *coletor) falha(nome, detalhe, sugestao string) {
	c.adicionar(SaudeFalha, nome, detalhe, sugestao)
}

func (c *coletor) relatorio() RelatorioSaude {
	r := RelatorioSaude{Data: time.Now().Format("2006-01-02 15:04:05"), Itens: c.itens}
	for _, i := range c.itens {
		switch i.Status {
		case SaudeOk:
			r.Ok++
		case SaudeAviso:
			r.Avisos++
		case SaudeFalha:
			r.Falhas++
		}
	}
	return r
}

func (r RelatorioSaude) CodigoSaida() int {
	switch {
	case r.Falhas > 0:
		return 2
	case r.Avisos > 0:
		return 1
	}
	return 0
}

func (r RelatorioSaude) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func (r RelatorioSaude) Imprimir() {
	PrintHeader(Tr("VERIFICAÇÃO DA INSTALAÇÃO", "INSTALLATION CHECK"))
	PrintInfo(r.Data)

	secao := ""
	for _, i := range r.Itens {
		if i.Secao != secao {
			secao = i.Secao
			PrintSection(secao)
		}
		texto := i.Nome
		if i.Detalhe != "" {
			texto += " — " + i.Detalhe
		}
		switch i.Status {
		case SaudeOk:
			PrintOk(texto)
		case SaudeAviso:
			PrintWarning(texto)
		case SaudeFalha:
			PrintFail(texto)
		}
		if i.Sugestao != "" {
			PrintInfo("→ " + i.Sugestao)
		}
	}

	PrintSection(Tr("Resumo", "Summary"))
	PrintInfo(fmt.Sprintf(Tr("%d ok · %d avisos · %d falhas", "%d ok · %d warnings · %d failures"), r.Ok, r.Avisos, r.Falhas))
}

func MotorPadrao() string {
	if temBinario("docker") || !temBinario("podman") {
		return "docker"
	}
	return "podman"
}

func VerificarSaude() RelatorioSaude {
	LoadEnvIntoState()
	c := &coletor{}
	composeFiles := findComposeFiles()

	motorOk := verificarMotor(c)

	instalados := map[string][]containerSaude{}
	if motorOk {
		instalados = listarInstalados(composeFiles)
		verificarContainers(c, instalados)
		verificarPortas(c, composeFiles, instalados)
	}

	verificarDiretorios(c, instalados)
	verificarDisco(c)
	if motorOk {
		verificarScrutiny(c, instalados)
	}
	verificarEnv(c, composeFiles, instalados)
	if motorOk {
		verificarVPN(c)
	}
	verificarRede(c, instalados)

	return c.relatorio()
}

func verificarMotor(c *coletor) bool {
	c.abrir(CONTAINER_ENGINE)
	engine := CONTAINER_ENGINE
	if !temBinario(engine) {
		c.falha(Tr("Instalação", "Installation"), fmt.Sprintf(Tr("%s não encontrado", "%s not found"), engine),
			Tr("Instale com: curl -fsSL https://get.docker.com | sh", "Install with: curl -fsSL https://get.docker.com | sh"))
		return false
	}
	stdout, _, err := run(engine, "--version")
	if err != nil {
		c.falha(capitalize(engine), fmt.Sprintf(Tr("'%s --version' falhou", "'%s --version' failed"), engine), "")
		return false
	}
	c.ok(capitalize(engine), strings.TrimSpace(stdout))

	if _, _, err := run(engine, "compose", "version"); err == nil {
		Compose_Standalone = false
		c.ok("Compose", Tr("plugin instalado", "plugin installed"))
	} else if engine == "podman" && temBinario("podman-compose") {
		Compose_Standalone = true
		c.ok("Compose", "podman-compose")
	} else {
		c.falha("Compose", Tr("não encontrado", "not found"),
			fmt.Sprintf(Tr("Instale o plugin '%s compose'", "Install the '%s compose' plugin"), engine))
	}

	if _, _, err := run(engine, "info"); err != nil {
		c.falha(Tr("Daemon", "Daemon"), Tr("não está rodando ou sem permissão", "not running or permission denied"),
			fmt.Sprintf("sudo systemctl start %s", engine))
		return false
	}
	c.ok(Tr("Daemon", "Daemon"), Tr("rodando", "running"))
	return true
}

func listarContainersProjeto(projeto string) []containerSaude {
	stdout, _, err := run(CONTAINER_ENGINE, "ps", "-a",
		"--filter", "label=com.docker.compose.project="+projeto,
		"--format", "{{.Names}}\t{{.State}}\t{{.Status}}")
	if err != nil {
		return nil
	}
	return interpretarContainers(stdout)
}

func interpretarContainers(saida string) []containerSaude {
	var lista []containerSaude
	for _, linha := range strings.Split(saida, "\n") {
		partes := strings.SplitN(strings.TrimSpace(linha), "\t", 3)
		if len(partes) < 3 {
			continue
		}
		lista = append(lista, containerSaude{partes[0], strings.ToLower(partes[1]), partes[2]})
	}
	slices.SortFunc(lista, func(a, b containerSaude) int { return strings.Compare(a.nome, b.nome) })
	return lista
}

func listarInstalados(composeFiles map[string]string) map[string][]containerSaude {
	instalados := map[string][]containerSaude{}
	for _, nome := range nomesOrdenados(composeFiles) {
		if lista := listarContainersProjeto(nome); len(lista) > 0 {
			instalados[nome] = lista
		}
	}
	return instalados
}

func avaliarContainer(ct containerSaude) (StatusSaude, string) {
	switch ct.estado {
	case "running":
		switch {
		case strings.Contains(ct.status, "(unhealthy)"):
			return SaudeFalha, Tr("rodando, mas não saudável", "running, but unhealthy")
		case strings.Contains(ct.status, "starting"):
			return SaudeAviso, Tr("iniciando (healthcheck em andamento)", "starting (healthcheck in progress)")
		case strings.Contains(ct.status, "(healthy)"):
			return SaudeOk, Tr("rodando, saudável", "running, healthy")
		}
		return SaudeOk, Tr("rodando", "running")
	case "restarting":
		return SaudeFalha, Tr("reiniciando em loop", "restarting in a loop")
	case "exited":
		if strings.HasPrefix(ct.status, "Exited (0)") {
			return SaudeOk, Tr("finalizado (exit 0)", "finished (exit 0)")
		}
		return SaudeFalha, Tr("parado: ", "stopped: ") + ct.status
	}
	return SaudeFalha, ct.estado
}

func verificarContainers(c *coletor, instalados map[string][]containerSaude) {
	c.abrir(Tr("Containers", "Containers"))
	if len(instalados) == 0 {
		c.aviso(Tr("Nenhum serviço instalado", "No installed services"),
			Tr("nenhum container dos serviços do repositório foi encontrado", "no containers from the repository services were found"),
			Tr("Use a opção de instalar do menu", "Use the install option from the menu"))
		return
	}
	for _, projeto := range nomesOrdenados(instalados) {
		for _, ct := range instalados[projeto] {
			status, detalhe := avaliarContainer(ct)
			sugestao := ""
			if status != SaudeOk {
				sugestao = fmt.Sprintf("%s logs %s", CONTAINER_ENGINE, ct.nome)
			}
			c.adicionar(status, ct.nome, detalhe, sugestao)
		}
	}
}

func portasTCPDoCompose(composePath string) []int {
	dados, err := os.ReadFile(composePath)
	if err != nil {
		return nil
	}
	var portas []int
	for _, linha := range strings.Split(string(dados), "\n") {
		m := rePortaTCP.FindStringSubmatch(strings.TrimRight(linha, "\r"))
		if m == nil || strings.EqualFold(m[2], "udp") {
			continue
		}
		if p, err := strconv.Atoi(m[1]); err == nil && !slices.Contains(portas, p) {
			portas = append(portas, p)
		}
	}
	slices.Sort(portas)
	return portas
}

type sondagem struct {
	aberta bool
	http   bool
	codigo int
}

func sondarPorta(porta int) sondagem {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	conn, err := net.DialTimeout("tcp", endereco, time.Second)
	if err != nil {
		return sondagem{}
	}
	conn.Close()

	cliente := &http.Client{
		Timeout:       3 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := cliente.Get("http://" + endereco + "/")
	if err != nil {
		return sondagem{aberta: true}
	}
	resp.Body.Close()
	return sondagem{aberta: true, http: true, codigo: resp.StatusCode}
}

func algumRodando(lista []containerSaude) bool {
	return slices.ContainsFunc(lista, func(ct containerSaude) bool { return ct.estado == "running" })
}

func verificarPortas(c *coletor, composeFiles map[string]string, instalados map[string][]containerSaude) {
	c.abrir(Tr("Portas", "Ports"))
	for _, projeto := range nomesOrdenados(instalados) {
		rodando := algumRodando(instalados[projeto])
		for _, porta := range portasTCPDoCompose(composeFiles[projeto]) {
			nome := fmt.Sprintf("%s :%d", projeto, porta)
			s := sondarPorta(porta)
			switch {
			case rodando && !s.aberta:
				c.falha(nome, Tr("sem resposta", "no response"), fmt.Sprintf("%s logs %s", CONTAINER_ENGINE, projeto))
			case rodando && s.http && s.codigo >= 500:
				c.aviso(nome, fmt.Sprintf("HTTP %d", s.codigo), fmt.Sprintf("%s logs %s", CONTAINER_ENGINE, projeto))
			case rodando && s.http:
				c.ok(nome, fmt.Sprintf("HTTP %d", s.codigo))
			case rodando:
				c.ok(nome, Tr("porta aberta (sem HTTP)", "port open (non-HTTP)"))
			case s.aberta:
				c.aviso(nome, Tr("porta ocupada por outro processo", "port in use by another process"),
					fmt.Sprintf("ss -ltnp 'sport = :%d'", porta))
			}
		}
	}
}

func donoDe(caminho string) (uid, gid int, ok bool) {
	info, err := os.Stat(caminho)
	if err != nil {
		return 0, 0, false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, false
	}
	return int(st.Uid), int(st.Gid), true
}

func verificarDiretorios(c *coletor, instalados map[string][]containerSaude) {
	c.abrir(Tr("Diretórios e permissões", "Directories and permissions"))
	esperado := resolvePuidPgid()
	if esperado == nil {
		c.aviso("PUID/PGID", Tr("não definidos no .env", "not set in .env"),
			Tr("Defina PUID e PGID no .env para validar o dono dos diretórios", "Set PUID and PGID in .env to validate directory owners"))
	}

	porProjeto := map[string][]string{}
	for _, subs := range SERVICE_SUBDIRS {
		for _, sub := range subs {
			projeto, _, _ := strings.Cut(sub, "/")
			if _, ok := instalados[projeto]; ok {
				porProjeto[projeto] = append(porProjeto[projeto], filepath.Join(BASE_DIR, sub))
			}
		}
	}

	for _, projeto := range nomesOrdenados(instalados) {
		dirs := porProjeto[projeto]
		if len(dirs) == 0 {
			continue
		}
		slices.Sort(dirs)
		var ausentes, errados []string
		for _, d := range dirs {
			if !isDir(d) {
				ausentes = append(ausentes, d)
				continue
			}
			if esperado == nil {
				continue
			}
			if uid, gid, ok := donoDe(d); ok && (uid != esperado.uid || gid != esperado.gid) {
				errados = append(errados, d)
			}
		}
		switch {
		case len(ausentes) > 0:
			c.falha(projeto, Tr("diretório ausente: ", "missing directory: ")+strings.Join(ausentes, ", "),
				"mkdir -p "+strings.Join(ausentes, " "))
		case len(errados) > 0:
			c.aviso(projeto, Tr("dono diferente de PUID/PGID: ", "owner differs from PUID/PGID: ")+strings.Join(errados, ", "),
				fmt.Sprintf("chown -R %d:%d %s", esperado.uid, esperado.gid, strings.Join(errados, " ")))
		default:
			c.ok(projeto, fmt.Sprintf(Tr("%d diretório(s) ok", "%d directory(ies) ok"), len(dirs)))
		}
	}

	if !isDir(MEDIA_DIR) {
		c.falha(MEDIA_DIR, Tr("biblioteca de mídia não existe", "media library does not exist"), "mkdir -p "+MEDIA_DIR)
		return
	}
	var faltando []string
	for _, sub := range MEDIA_SUBDIRS {
		if !isDir(filepath.Join(MEDIA_DIR, sub)) {
			faltando = append(faltando, sub)
		}
	}
	if len(faltando) > 0 {
		c.aviso(MEDIA_DIR, Tr("subpastas ausentes: ", "missing subfolders: ")+strings.Join(faltando, ", "), "")
		return
	}
	detalhe := Tr("pasta comum", "regular folder")
	if isMount(MEDIA_DIR) {
		detalhe = Tr("disco montado", "mounted disk")
	}
	c.ok(MEDIA_DIR, detalhe)
}

func usoDisco(caminho string) (livreGB, totalGB float64, err error) {
	var st syscall.Statfs_t
	if err = syscall.Statfs(primeiroExistente(caminho), &st); err != nil {
		return 0, 0, err
	}
	const gb = 1024 * 1024 * 1024
	return float64(st.Bavail) * float64(st.Bsize) / gb, float64(st.Blocks) * float64(st.Bsize) / gb, nil
}

func avaliarDisco(livreGB, totalGB float64, minimoGB int) StatusSaude {
	if totalGB <= 0 {
		return SaudeFalha
	}
	percentual := livreGB / totalGB * 100
	switch {
	case percentual < percentualDiscoCritico || livreGB < float64(minimoGB):
		return SaudeFalha
	case percentual < percentualDiscoAviso:
		return SaudeAviso
	}
	return SaudeOk
}

func verificarDisco(c *coletor) {
	c.abrir(Tr("Disco", "Disk"))
	alvos := []struct {
		rotulo  string
		caminho string
		minimo  int
	}{
		{Tr("dados", "data"), BASE_DIR, MIN_DISK_SPACE_DATA_GB},
		{Tr("mídia", "media"), MEDIA_DIR, MIN_DISK_SPACE_MEDIA_GB},
	}
	for _, a := range alvos {
		nome := fmt.Sprintf("%s (%s)", a.rotulo, a.caminho)
		livre, total, err := usoDisco(a.caminho)
		if err != nil {
			c.falha(nome, err.Error(), "")
			continue
		}
		detalhe := fmt.Sprintf(Tr("%.1f GB livres de %.1f GB (%.0f%%)", "%.1f GB free of %.1f GB (%.0f%%)"), livre, total, livre/total*100)
		status := avaliarDisco(livre, total, a.minimo)
		sugestao := ""
		if status != SaudeOk {
			sugestao = Tr("Libere espaço ou amplie o disco", "Free up space or expand the disk")
		}
		c.adicionar(status, nome, detalhe, sugestao)
	}
}

type resumoScrutiny struct {
	Data struct {
		Summary map[string]struct {
			Device struct {
				Nome   string `json:"device_name"`
				Status int    `json:"device_status"`
			} `json:"device"`
		} `json:"summary"`
	} `json:"data"`
}

func interpretarScrutiny(corpo []byte) (total int, reprovados []string, err error) {
	var r resumoScrutiny
	if err = json.Unmarshal(corpo, &r); err != nil {
		return 0, nil, err
	}
	for wwn, d := range r.Data.Summary {
		total++
		if d.Device.Status != 0 {
			nome := d.Device.Nome
			if nome == "" {
				nome = wwn
			}
			reprovados = append(reprovados, nome)
		}
	}
	slices.Sort(reprovados)
	return total, reprovados, nil
}

func verificarScrutiny(c *coletor, instalados map[string][]containerSaude) {
	if !algumRodando(instalados["scrutiny"]) {
		return
	}
	c.abrir(Tr("Saúde dos discos (Scrutiny)", "Disk health (Scrutiny)"))
	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Get(fmt.Sprintf("http://127.0.0.1:%d/api/summary", portaScrutiny))
	if err != nil {
		c.aviso("S.M.A.R.T.", Tr("não foi possível consultar o Scrutiny", "could not query Scrutiny"), "")
		return
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil || resp.StatusCode != http.StatusOK {
		c.aviso("S.M.A.R.T.", fmt.Sprintf("Scrutiny HTTP %d", resp.StatusCode), "")
		return
	}
	total, reprovados, err := interpretarScrutiny(corpo)
	switch {
	case err != nil:
		c.aviso("S.M.A.R.T.", Tr("resposta do Scrutiny não reconhecida", "unrecognized Scrutiny response"), "")
	case total == 0:
		c.aviso("S.M.A.R.T.", Tr("nenhum disco reportado ainda", "no disks reported yet"),
			Tr("Aguarde a primeira coleta ou rode o collector do Scrutiny", "Wait for the first collection or run the Scrutiny collector"))
	case len(reprovados) > 0:
		c.falha("S.M.A.R.T.", Tr("disco(s) com falha: ", "failing disk(s): ")+strings.Join(reprovados, ", "),
			fmt.Sprintf("http://127.0.0.1:%d", portaScrutiny))
	default:
		c.ok("S.M.A.R.T.", fmt.Sprintf(Tr("%d disco(s) aprovados", "%d disk(s) passing"), total))
	}
}

func variaveisIndefinidas(conteudo string, definidas map[string]string) []string {
	var faltando []string
	for _, m := range reInterpolacao.FindAllStringSubmatch(conteudo, -1) {
		if len(m[1]) != 1 {
			continue
		}
		chave := m[2]
		if _, ok := definidas[chave]; ok {
			continue
		}
		if _, ok := os.LookupEnv(chave); ok {
			continue
		}
		if !slices.Contains(faltando, chave) {
			faltando = append(faltando, chave)
		}
	}
	slices.Sort(faltando)
	return faltando
}

func chavesVazias(valores map[string]string) []string {
	var vazias []string
	for chave, valor := range valores {
		if valor == "" || rePlaceholder.MatchString(valor) {
			vazias = append(vazias, chave)
		}
	}
	slices.Sort(vazias)
	return vazias
}

func verificarEnv(c *coletor, composeFiles map[string]string, instalados map[string][]containerSaude) {
	c.abrir(".env")
	raiz := envPath()
	if !existe(raiz) {
		c.aviso(raiz, Tr("arquivo ausente", "file missing"), Tr("Rode o instalador para criá-lo", "Run the installer to create it"))
	}
	base := lerEnv(raiz)
	problemas := 0

	if vazias := chavesVazias(base); len(vazias) > 0 {
		problemas++
		c.aviso(raiz, Tr("variáveis vazias ou com valor de exemplo: ", "empty or placeholder variables: ")+strings.Join(vazias, ", "), "")
	}

	for _, projeto := range nomesOrdenados(instalados) {
		composePath := composeFiles[projeto]
		dir := filepath.Dir(composePath)
		definidas := map[string]string{"DATA_DIR": BASE_DIR, "MEDIA_DIR": MEDIA_DIR}
		for k, v := range base {
			definidas[k] = v
		}
		local := lerEnv(filepath.Join(dir, ".env"))
		for k, v := range local {
			definidas[k] = v
		}

		if vazias := chavesVazias(local); len(vazias) > 0 {
			problemas++
			c.aviso(projeto, Tr("variáveis vazias ou com valor de exemplo: ", "empty or placeholder variables: ")+strings.Join(vazias, ", "),
				filepath.Join(dir, ".env"))
		}
		dados, err := os.ReadFile(composePath)
		if err != nil {
			continue
		}
		if faltando := variaveisIndefinidas(string(dados), definidas); len(faltando) > 0 {
			problemas++
			c.aviso(projeto, Tr("variáveis do compose sem valor: ", "compose variables without a value: ")+strings.Join(faltando, ", "),
				Tr("Adicione-as ao .env", "Add them to .env"))
		}
	}

	if problemas == 0 {
		c.ok(".env", Tr("completo, sem variáveis vazias", "complete, no empty variables"))
	}
}

func consultarIP(cliente *http.Client) (string, error) {
	resp, err := cliente.Get(urlIPPublico)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(corpo)), nil
}

func containerExiste(nome string) (rodando, presente bool) {
	stdout, _, err := run(CONTAINER_ENGINE, "ps", "-a", "--filter", "name=^"+nome+"$", "--format", "{{.State}}")
	estado := strings.ToLower(strings.TrimSpace(stdout))
	if err != nil || estado == "" {
		return false, false
	}
	return estado == "running", true
}

func verificarVPN(c *coletor) {
	rodando, presente := containerExiste("gluetun")
	if !presente {
		return
	}
	c.abrir("VPN")
	if !rodando {
		c.falha("gluetun", Tr("parado", "stopped"), fmt.Sprintf("%s logs gluetun", CONTAINER_ENGINE))
		return
	}

	real, errReal := consultarIP(&http.Client{Timeout: 8 * time.Second})
	via, _, errVPN := run(CONTAINER_ENGINE, "exec", "gluetun", "wget", "-qO-", "-T", "8", urlIPPublico)
	via = strings.TrimSpace(via)
	switch {
	case errVPN != nil || via == "":
		c.falha("gluetun", Tr("sem conectividade pelo túnel", "no connectivity through the tunnel"), fmt.Sprintf("%s logs gluetun", CONTAINER_ENGINE))
	case errReal != nil:
		c.aviso("gluetun", Tr("túnel ativo, mas não foi possível obter o IP real para comparar", "tunnel is up, but the real IP could not be fetched to compare"), "")
	case via == real:
		c.falha("gluetun", Tr("o IP pela VPN é igual ao IP real: o tráfego está vazando", "the VPN IP equals the real IP: traffic is leaking"),
			fmt.Sprintf("%s logs gluetun", CONTAINER_ENGINE))
	default:
		c.ok("gluetun", Tr("túnel ativo, IP público diferente do IP real", "tunnel is up, public IP differs from the real IP"))
	}

	if _, existeQb := containerExiste("qbittorrent"); existeQb {
		stdout, _, err := run(CONTAINER_ENGINE, "inspect", "-f", "{{.HostConfig.NetworkMode}}", "qbittorrent")
		if err == nil {
			if strings.HasPrefix(strings.TrimSpace(stdout), "container:") {
				c.ok("qbittorrent", Tr("usa a rede do gluetun", "uses the gluetun network"))
			} else {
				c.aviso("qbittorrent", Tr("não usa a rede do gluetun: o tráfego não passa pela VPN", "does not use the gluetun network: traffic bypasses the VPN"),
					"docs/gluetun-qbittorrent.md")
			}
		}
	}
}

func resolverNome(r *net.Resolver) error {
	ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelar()
	_, err := r.LookupHost(ctx, "example.com")
	return err
}

func verificarRede(c *coletor, instalados map[string][]containerSaude) {
	c.abrir(Tr("Rede e DNS", "Network and DNS"))
	if conn, err := net.DialTimeout("tcp", "1.1.1.1:443", 3*time.Second); err != nil {
		c.falha(Tr("Internet", "Internet"), Tr("sem acesso externo", "no external access"), "")
	} else {
		conn.Close()
		c.ok(Tr("Internet", "Internet"), Tr("acesso externo ok", "external access ok"))
	}

	if err := resolverNome(net.DefaultResolver); err != nil {
		c.falha(Tr("DNS do sistema", "System DNS"), err.Error(), "")
	} else {
		c.ok(Tr("DNS do sistema", "System DNS"), Tr("resolvendo nomes", "resolving names"))
	}

	if algumRodando(instalados["adguard"]) {
		adguard := &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "udp", "127.0.0.1:53")
			},
		}
		if err := resolverNome(adguard); err != nil {
			c.falha("AdGuard Home", Tr("não respondeu à consulta DNS em 127.0.0.1:53", "did not answer a DNS query on 127.0.0.1:53"),
				fmt.Sprintf("%s logs adguardhome", CONTAINER_ENGINE))
		} else {
			c.ok("AdGuard Home", Tr("respondendo consultas DNS", "answering DNS queries"))
		}
	}
}

func fluxoVerificarSaude() {
	CONTAINER_ENGINE = chooseEngine()
	relatorio := VerificarSaude()
	relatorio.Imprimir()
	Registrar("health_check", "ok", relatorio.Ok, "warnings", relatorio.Avisos, "failures", relatorio.Falhas)
}
