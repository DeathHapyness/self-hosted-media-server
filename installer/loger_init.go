package installer

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

//go:embed loger/loger.service
var logerUnit string

//go:embed loger/loger.openrc
var logerOpenRC string

//go:embed loger/loger.runit
var logerRunit string

//go:embed loger/loger-web.service
var logerWebUnit string

//go:embed loger/loger-web.openrc
var logerWebOpenRC string

//go:embed loger/loger-web.runit
var logerWebRunit string

const (
	LOGER_UNIT       = "/etc/systemd/system/loger.service"
	LOGER_OPENRC     = "/etc/init.d/loger"
	LOGER_WEB_UNIT   = "/etc/systemd/system/loger-web.service"
	LOGER_WEB_OPENRC = "/etc/init.d/loger-web"
)

type modelosInit struct {
	unit   string
	openrc string
	runit  string
}

type initLoger struct {
	nome        string
	arquivo     string
	conteudo    string
	modo        os.FileMode
	link        string
	ativar      [][]string
	desativar   [][]string
	aposRemover [][]string
	status      string
	logs        string
}

func detectarInitLoger(dir func(string) bool, bin func(string) bool) *initLoger {
	return detectarInit("loger", modelosInit{logerUnit, logerOpenRC, logerRunit}, dir, bin)
}

func detectarInitLogerWeb(endereco string, dir func(string) bool, bin func(string) bool) *initLoger {
	sub := strings.NewReplacer("{{ENDERECO}}", endereco)
	return detectarInit("loger-web", modelosInit{sub.Replace(logerWebUnit), sub.Replace(logerWebOpenRC), sub.Replace(logerWebRunit)}, dir, bin)
}

func detectarInit(servico string, m modelosInit, dir func(string) bool, bin func(string) bool) *initLoger {
	switch {
	case dir("/run/systemd/system") && bin("systemctl"):
		return &initLoger{
			nome:        "systemd",
			arquivo:     "/etc/systemd/system/" + servico + ".service",
			conteudo:    m.unit,
			modo:        0o644,
			ativar:      [][]string{{"systemctl", "daemon-reload"}, {"systemctl", "enable", "--now", servico}},
			desativar:   [][]string{{"systemctl", "disable", "--now", servico}},
			aposRemover: [][]string{{"systemctl", "daemon-reload"}},
			status:      "systemctl status " + servico,
			logs:        "journalctl -u " + servico + " -n 50",
		}
	case dir("/run/openrc") && bin("rc-update") && bin("rc-service"):
		return &initLoger{
			nome:      "OpenRC",
			arquivo:   "/etc/init.d/" + servico,
			conteudo:  m.openrc,
			modo:      0o755,
			ativar:    [][]string{{"rc-update", "add", servico, "default"}, {"rc-service", servico, "start"}},
			desativar: [][]string{{"rc-service", servico, "stop"}, {"rc-update", "del", servico, "default"}},
			status:    "rc-service " + servico + " status",
			logs:      "rc-service " + servico + " status",
		}
	case bin("sv") && bin("runsvdir"):
		base, servicos := pastasRunit(dir)
		if servicos == "" {
			return nil
		}
		return &initLoger{
			nome:      "runit",
			arquivo:   filepath.Join(base, servico, "run"),
			conteudo:  m.runit,
			modo:      0o755,
			link:      filepath.Join(servicos, servico),
			desativar: [][]string{{"sv", "down", servico}},
			status:    "sv status " + servico,
			logs:      "sv status " + servico,
		}
	}
	return nil
}

func pastasRunit(dir func(string) bool) (base, servicos string) {
	if dir("/etc/runit/sv") && dir("/run/runit/service") {
		return "/etc/runit/sv", "/run/runit/service"
	}
	for _, s := range []string{"/var/service", "/etc/service"} {
		if dir(s) {
			return "/etc/sv", s
		}
	}
	return "", ""
}

func arquivosServicoLoger() []string {
	return []string{
		"/var/service/loger",
		"/etc/service/loger",
		"/run/runit/service/loger",
		"/etc/sv/loger",
		"/etc/runit/sv/loger",
		LOGER_OPENRC,
		LOGER_UNIT,
	}
}

func arquivosServicoLogerWeb() []string {
	return []string{
		"/var/service/loger-web",
		"/etc/service/loger-web",
		"/run/runit/service/loger-web",
		"/etc/sv/loger-web",
		"/etc/runit/sv/loger-web",
		LOGER_WEB_OPENRC,
		LOGER_WEB_UNIT,
	}
}

func existeLink(caminho string) bool {
	_, err := os.Lstat(caminho)
	return err == nil
}

func (i *initLoger) instalado() bool {
	if i.link != "" {
		return existe(i.arquivo) && existeLink(i.link)
	}
	return existe(i.arquivo)
}

func (i *initLoger) criar() error {
	if err := os.MkdirAll(filepath.Dir(i.arquivo), 0o755); err != nil {
		return err
	}
	if !existe(i.arquivo) {
		if err := os.WriteFile(i.arquivo, []byte(i.conteudo), i.modo); err != nil {
			return err
		}
	}
	if i.link != "" && !existeLink(i.link) {
		return os.Symlink(filepath.Dir(i.arquivo), i.link)
	}
	return nil
}

func rodarComandos(cmds [][]string) (string, error) {
	for _, c := range cmds {
		if _, stderr, err := run(c[0], c[1:]...); err != nil {
			return stderr, err
		}
	}
	return "", nil
}

func juntarComandos(cmds [][]string) string {
	partes := make([]string, len(cmds))
	for i, c := range cmds {
		partes[i] = strings.Join(c, " ")
	}
	return strings.Join(partes, " && ")
}
