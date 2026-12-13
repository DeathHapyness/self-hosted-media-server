#  Verificação da instalação (doctor)

O instalador tem um comando que confere se o servidor está saudável depois de instalado e mostra o resultado como um **relatório**. Ele só lê o estado da máquina: não altera nada.

Pode ser usado de três formas, todas com a mesma lógica:

| Onde | Como |
|---|---|
| Terminal | `./instalador doctor` |
| Script, cron ou n8n | `./instalador doctor --json` |
| Menu do instalador (terminal ou [modo web](modo-web.md)) | opção `5) Verificar instalação` |

O comando `doctor` não exige `sudo`, mas sem acesso ao Docker (usuário fora do grupo `docker`) o relatório aponta falha no daemon. Nesse caso rode com `sudo`.

---

## O que é verificado

| Seção | O que confere |
|---|---|
| Docker / Podman | binário instalado, Compose disponível e daemon rodando |
| Containers | estado de cada container dos serviços instalados e healthcheck (`healthy`, `unhealthy`, `starting`) |
| Portas | uma requisição HTTP em cada porta TCP publicada. Porta ocupada por outro processo, quando o container está parado, vira aviso |
| Diretórios e permissões | pastas de dados de cada serviço instalado, dono igual ao `PUID`/`PGID` do `.env`, pasta de mídia e subpastas |
| Disco | espaço livre em `DATA_DIR` e `MEDIA_DIR` |
| Saúde dos discos (Scrutiny) | S.M.A.R.T. reportado pelo Scrutiny, se ele estiver rodando |
| `.env` | variáveis vazias ou com valor de exemplo e `${VAR}` usadas no compose sem valor definido |
| VPN | se existir um container `gluetun`: túnel ativo, IP público diferente do IP real e qBittorrent usando a rede do gluetun |
| Rede e DNS | acesso à internet, DNS do sistema e DNS do AdGuard Home, se ele estiver rodando |

Só entram na verificação os serviços que têm container criado. Um serviço do repositório que você não instalou não aparece como falha.

### Regras de status

* **Container:** `running` é ok. `(unhealthy)` e `restarting` são falha. `(health: starting)` é aviso. Um container que terminou com `Exited (0)` é ok, e qualquer outra saída é falha.
* **Porta:** qualquer resposta HTTP é ok, menos `5xx`, que é aviso. Porta aberta sem HTTP também é ok. Sem resposta, com o container rodando, é falha.
* **Disco:** menos de 15% livre é aviso. Menos de 5% livre, ou menos que o mínimo do instalador (2 GB em dados, 5 GB em mídia), é falha.

---

## Exemplo de relatório

```text
========================================
       VERIFICAÇÃO DA INSTALAÇÃO
========================================

    2026-12-12 14:03:11

docker
[✓] Docker — Docker version 29.10.1
[✓] Compose — plugin instalado
[✓] Daemon — rodando

Containers
[✓] jellyfin — rodando, saudável
[✗] qbittorrent — parado: Exited (1) 3 minutes ago
    → docker logs qbittorrent

Portas
[✓] jellyfin :8096 — HTTP 200
[✗] radarr :7878 — sem resposta
    → docker logs radarr

Disco
[✓] dados (/opt/media-server) — 114.4 GB livres de 438.5 GB (26%)

Resumo
    14 ok · 2 avisos · 2 falhas
```

Cada item é `[✓]` ok, `[!]` aviso ou `[✗]` falha. Os itens com aviso ou falha trazem uma linha `→` com o comando ou o caminho que ajuda a resolver.

---

## Código de saída

| Código | Significado |
|---|---|
| `0` | tudo ok |
| `1` | só avisos |
| `2` | ao menos uma falha |

Isso permite usar o comando em automações:

```bash
./instalador doctor > /dev/null || echo "servidor precisa de atenção"
```

---

## Saída em JSON

```bash
./instalador doctor --json
```

```json
{
  "date": "2026-12-12 14:03:11",
  "items": [
    {
      "section": "Containers",
      "name": "qbittorrent",
      "status": "failure",
      "detail": "parado: Exited (1) 3 minutes ago",
      "suggestion": "docker logs qbittorrent"
    }
  ],
  "ok": 14,
  "warnings": 2,
  "failures": 2
}
```

`status` é `ok`, `warning` ou `failure`. Os campos `detail` e `suggestion` são omitidos quando vazios. Os textos seguem o idioma do sistema (`LANG`/`LC_ALL`): português ou inglês.

---

## Observações

* **Privacidade da VPN:** para comparar o IP, o instalador consulta `https://api.ipify.org` uma vez pelo host e uma vez de dentro do container `gluetun`. Os IPs não são exibidos nem gravados no relatório.
* **Scrutiny:** a consulta usa `http://127.0.0.1:8090/api/summary`. Se você mudou a porta no compose, o item aparece como aviso.
* **Podman:** funciona com Podman e `podman-compose`. Se Docker e Podman estiverem instalados, o `doctor` usa o Docker; o menu pergunta qual usar.
* **Histórico:** rodar pelo menu registra um evento `health_check` no [histórico do instalador](installer-actions.md). O comando `doctor` não grava histórico.

Para problemas encontrados, veja também o [troubleshooting](troubleshooting.md).
