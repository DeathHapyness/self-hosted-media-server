package installer

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAvaliarContainer(t *testing.T) {
	casos := []struct {
		ct       containerSaude
		esperado StatusSaude
	}{
		{containerSaude{"a", "running", "Up 2 hours"}, SaudeOk},
		{containerSaude{"a", "running", "Up 2 hours (healthy)"}, SaudeOk},
		{containerSaude{"a", "running", "Up 5 seconds (health: starting)"}, SaudeAviso},
		{containerSaude{"a", "running", "Up 2 hours (unhealthy)"}, SaudeFalha},
		{containerSaude{"a", "restarting", "Restarting (1) 3 seconds ago"}, SaudeFalha},
		{containerSaude{"a", "exited", "Exited (0) 1 hour ago"}, SaudeOk},
		{containerSaude{"a", "exited", "Exited (137) 1 hour ago"}, SaudeFalha},
		{containerSaude{"a", "dead", "Dead"}, SaudeFalha},
	}
	for _, c := range casos {
		if obtido, _ := avaliarContainer(c.ct); obtido != c.esperado {
			t.Errorf("avaliarContainer(%+v) = %s, esperado %s", c.ct, obtido, c.esperado)
		}
	}
}

func TestInterpretarContainers(t *testing.T) {
	saida := "sonarr\trunning\tUp 1 hour (healthy)\nradarr\texited\tExited (1) 2 minutes ago\n\nlixo\n"
	obtido := interpretarContainers(saida)
	esperado := []containerSaude{
		{"radarr", "exited", "Exited (1) 2 minutes ago"},
		{"sonarr", "running", "Up 1 hour (healthy)"},
	}
	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("obtido %+v", obtido)
	}
}

func TestPortasTCPDoCompose(t *testing.T) {
	compose := `services:
  app:
    ports:
      - "8096:8096"
      - "127.0.0.1:9000:9000"
      - 7359:7359/udp
      - "53:53/tcp"
      - "8096:8096"
    volumes:
      - ./config:/config
`
	caminho := filepath.Join(t.TempDir(), "docker-compose.yml")
	if err := os.WriteFile(caminho, []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}
	obtido := portasTCPDoCompose(caminho)
	esperado := []int{53, 8096, 9000}
	if !reflect.DeepEqual(obtido, esperado) {
		t.Errorf("obtido %v, esperado %v", obtido, esperado)
	}
}

func TestAvaliarDisco(t *testing.T) {
	casos := []struct {
		livre, total float64
		minimo       int
		esperado     StatusSaude
	}{
		{500, 1000, 5, SaudeOk},
		{100, 1000, 5, SaudeAviso},
		{30, 1000, 5, SaudeFalha},
		{4, 10, 5, SaudeFalha},
		{0, 0, 5, SaudeFalha},
	}
	for _, c := range casos {
		if obtido := avaliarDisco(c.livre, c.total, c.minimo); obtido != c.esperado {
			t.Errorf("avaliarDisco(%v, %v, %d) = %s, esperado %s", c.livre, c.total, c.minimo, obtido, c.esperado)
		}
	}
}

func TestVariaveisIndefinidas(t *testing.T) {
	conteudo := "a: ${DATA_DIR}/x\nb: ${COM_PADRAO:-1}\nc: $${ESCAPADA}\nd: ${FALTA}\ne: ${TZ_TESTE_DEFINIDA}"
	t.Setenv("TZ_TESTE_DEFINIDA", "x")
	obtido := variaveisIndefinidas(conteudo, map[string]string{"DATA_DIR": "/opt"})
	if !reflect.DeepEqual(obtido, []string{"FALTA"}) {
		t.Errorf("obtido %v", obtido)
	}
}

func TestChavesVazias(t *testing.T) {
	obtido := chavesVazias(map[string]string{"A": "", "B": "ok", "C": "SUA SENHA AQUI"})
	if !reflect.DeepEqual(obtido, []string{"A", "C"}) {
		t.Errorf("obtido %v", obtido)
	}
}

func TestInterpretarScrutiny(t *testing.T) {
	corpo := []byte(`{"data":{"summary":{"w1":{"device":{"device_name":"sda","device_status":0}},"w2":{"device":{"device_name":"sdb","device_status":1}}}}}`)
	total, reprovados, err := interpretarScrutiny(corpo)
	if err != nil || total != 2 || !reflect.DeepEqual(reprovados, []string{"sdb"}) {
		t.Errorf("total=%d reprovados=%v err=%v", total, reprovados, err)
	}
	if _, _, err := interpretarScrutiny([]byte("nao-json")); err == nil {
		t.Error("esperava erro para JSON inválido")
	}
}

func TestCodigoSaida(t *testing.T) {
	casos := []struct {
		r        RelatorioSaude
		esperado int
	}{
		{RelatorioSaude{Ok: 3}, 0},
		{RelatorioSaude{Ok: 3, Avisos: 1}, 1},
		{RelatorioSaude{Avisos: 1, Falhas: 1}, 2},
	}
	for _, c := range casos {
		if obtido := c.r.CodigoSaida(); obtido != c.esperado {
			t.Errorf("CodigoSaida(%+v) = %d, esperado %d", c.r, obtido, c.esperado)
		}
	}
}
