package installer

import (
	"fmt"
	"log/slog"
	"net"
	"strings"
)

const (
	LOGER_WEB_PORTA = "8686"
	LOGER_WEB_LOCAL = "127.0.0.1:" + LOGER_WEB_PORTA
	LOGER_WEB_REDE  = "0.0.0.0:" + LOGER_WEB_PORTA
	LOGER_WEB_TOKEN = "/etc/loger/web.token"
)

func initWebDoSistema(endereco string) *initLoger {
	return detectarInitLogerWeb(endereco, isDir, temBinario)
}

func logerWebInstalado() bool {
	for _, alvo := range arquivosServicoLogerWeb() {
		if existeLink(alvo) {
			return true
		}
	}
	return false
}

func logerSuportaWeb() bool {
	saida, _, err := run(LOGER_BIN, "help")
	return err == nil && strings.Contains(saida, "loger web")
}

func portaWebLivre(endereco string) bool {
	ln, err := net.Listen("tcp", endereco)
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func perguntarLogerWeb() string {
	PrintSection(Tr("Interface web do Loger (opcional)", "Loger web interface (optional)"))
	PrintInfo(Tr("Uma página no navegador para ver logins, alertas, comandos por sessão, falhas de SSH "+
		"e a integridade dos logs. É somente leitura, roda separada da coleta e protegida por um token.",
		"A browser page to see logins, alerts, per-session commands, SSH failures and log integrity. "+
			"It is read-only, runs apart from the collector and is protected by a token."))
	PrintInfo(fmt.Sprintf(Tr("Por padrão abre só neste servidor, em http://%s (sem HTTPS). Detalhes em docs/loger.md.",
		"By default it only opens on this server, at http://%s (no HTTPS). Details in docs/loger.md."), LOGER_WEB_LOCAL))

	resposta := readLine(Tr("\nAtivar a interface web do Loger? [s/N]: ", "\nEnable the Loger web interface? [y/N]: "))
	if !Confirmou(resposta, false) {
		PrintInfo(Tr("Interface web desativada: o Loger continua só pelo terminal", "Web interface disabled: Loger stays terminal-only"))
		Registrar("loger_web", "enabled", false)
		return ""
	}

	endereco := LOGER_WEB_LOCAL
	PrintWarning(Tr("Liberar na rede local deixa os dados de auditoria acessíveis a qualquer aparelho dela, "+
		"só com o token e sem HTTPS. Prefira VPN (Tailscale) ou um proxy reverso com HTTPS para acesso de fora.",
		"Exposing it on the local network makes the audit data reachable from any device on it, "+
			"with only the token and no HTTPS. Prefer a VPN (Tailscale) or a reverse proxy with HTTPS for outside access."))
	resposta = readLine(Tr("Liberar o acesso pela rede local, e não só neste servidor? [s/N]: ",
		"Expose it on the local network, not only on this server? [y/N]: "))
	if Confirmou(resposta, false) {
		endereco = LOGER_WEB_REDE
	}
	PrintOk(fmt.Sprintf(Tr("Interface web será instalada em %s", "Web interface will be installed on %s"), endereco))
	Registrar("loger_web", "enabled", true, "listen", endereco)
	return endereco
}

func instalarLogerWeb(endereco string) {
	PrintSection(Tr("Instalando a interface web do Loger...", "Installing the Loger web interface..."))

	ini := initWebDoSistema(endereco)
	if ini == nil {
		PrintWarning(Tr("Nenhum init suportado encontrado: a interface web não foi instalada. "+
			"Rode 'loger web' em primeiro plano pelo init da distro (veja docs/loger.md).",
			"No supported init found: the web interface was not installed. "+
				"Keep 'loger web' running in the foreground with your distro's init (see docs/loger.md)."))
		Registrar("loger_web", "result", "skipped", "reason", "unsupported init")
		return
	}

	if DRY_RUN {
		if !existe(ini.arquivo) {
			PrintInfo(fmt.Sprintf(Tr("[dry-run] criaria %s (%s) escutando em %s", "[dry-run] would create %s (%s) listening on %s"), ini.arquivo, ini.nome, endereco))
		}
		if ini.link != "" && !existeLink(ini.link) {
			PrintInfo(fmt.Sprintf(Tr("[dry-run] criaria o link %s", "[dry-run] would create the link %s"), ini.link))
		}
		if len(ini.ativar) > 0 {
			PrintInfo(Tr("[dry-run] rodaria: ", "[dry-run] would run: ") + juntarComandos(ini.ativar))
		}
		return
	}

	if !existe(LOGER_BIN) {
		PrintWarning(Tr("O binário do Loger não está instalado: a interface web não foi instalada.",
			"The Loger binary is not installed: the web interface was not installed."))
		Registrar("loger_web", "result", "skipped", "reason", "no loger binary")
		return
	}
	if !logerSuportaWeb() {
		PrintWarning(Tr("O Loger instalado não tem o comando 'loger web' (versão antiga). "+
			"Atualize: sudo rm "+LOGER_BIN+" e rode o instalador de novo com uma imagem mais nova.",
			"The installed Loger has no 'loger web' command (old version). "+
				"Update it: sudo rm "+LOGER_BIN+" and run the installer again with a newer image."))
		Registrar("loger_web", "result", "skipped", "reason", "loger without web")
		return
	}

	if ini.instalado() {
		PrintOk(ini.arquivo + Tr(" já existe, mantido", " already exists, kept"))
	} else {
		if !portaWebLivre(endereco) {
			PrintWarning(fmt.Sprintf(Tr("A porta %s já está em uso: a interface web não foi instalada.",
				"Port %s is already in use: the web interface was not installed."), LOGER_WEB_PORTA))
			Registrar("loger_web", "result", "skipped", "reason", "port in use")
			return
		}
		if err := ini.criar(); err != nil {
			PrintWarning(Tr("Não foi possível criar ", "Could not create ") + ini.arquivo + ": " + err.Error())
			Registrar("loger_web", "result", "failed", "error", err.Error())
			return
		}
		PrintOk(fmt.Sprintf(Tr("%s criado (%s)", "%s created (%s)"), ini.arquivo, ini.nome))
	}

	if stderr, err := rodarComandos(ini.ativar); err != nil {
		slog.Warn("Starting loger-web failed", "init", ini.nome, "stderr", stderr)
		PrintWarning(Tr("Não foi possível iniciar a interface web: ", "Could not start the web interface: ") + stderr)
		PrintInfo(Tr("Veja o motivo com: ", "See why with: ") + ini.logs)
		Registrar("loger_web", "result", "failed", "init", ini.nome, "error", stderr)
		return
	}
	PrintOk(fmt.Sprintf(Tr("Interface web ativa (%s)", "Web interface active (%s)"), ini.status))
	PrintInfo(fmt.Sprintf(Tr("Abra http://%s/ no navegador. O token de acesso fica em %s (leia com: sudo cat %s).",
		"Open http://%s/ in your browser. The access token is in %s (read it with: sudo cat %s)."),
		enderecoParaMostrar(endereco), LOGER_WEB_TOKEN, LOGER_WEB_TOKEN))
	Registrar("loger_web", "result", "installed", "init", ini.nome, "listen", endereco)
}

func enderecoParaMostrar(endereco string) string {
	if strings.HasPrefix(endereco, "0.0.0.0:") {
		return Tr("IP-DO-SERVIDOR", "SERVER-IP") + ":" + LOGER_WEB_PORTA
	}
	return endereco
}
