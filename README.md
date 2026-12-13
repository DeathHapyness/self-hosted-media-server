<h1 align="center">Self-Hosted Media Server</h1>

<div align="center">

🇧🇷 **Português** | [🇺🇸 English](README.en.md)

  <picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/banner-verde-agua.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/banner-claro.png">
  <img src="assets/banner-verde-agua.png" alt="Self-Hosted Media Server" width="900">
</picture>

![Linux](https://img.shields.io/badge/Linux-platform-FCC624?style=flat&labelColor=11120f&logo=linux&logoColor=white)
![Go](https://img.shields.io/badge/Go-installer-00ADD8?style=flat&labelColor=11120f&logo=go&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-containers-2496ED?style=flat&labelColor=11120f&logo=docker&logoColor=white)
![Podman](https://img.shields.io/badge/Podman-containers-892CA0?style=flat&labelColor=11120f&logo=podman&logoColor=white)

[![Buy Me a Coffee](https://img.shields.io/badge/Buy_Me_a_Coffee-support-FFDD00?style=flat&labelColor=11120f&logo=buymeacoffee&logoColor=white)](https://buymeacoffee.com/rique.dev)
[![XERJ Corpus Hub contributor](https://hub.xerj.org/contributors/DeathHapyness/badge.svg)](https://hub.xerj.org/contributors/DeathHapyness)
</div>

<div align="center">

Servidor de mídia **self-hosted** executado em Linux utilizando Docker e Docker Compose.

O projeto reúne serviços para gerenciamento, organização, monitoramento e reprodução de:

* Filmes
* Séries
* Música
* Downloads
* Indexadores
* Solicitações de filmes e séries
* DNS / Bloqueio de anúncios
* Acesso remoto
* Monitoramento e métricas
* Dashboards
* Logs dos containers
* Gerenciamento de arquivos
* Monitoramento de discos
* Dashboard dos serviços
* Remoção de metadados de imagens e vídeos
* Automação de workflows
* Monitoramento de tráfego de rede
* Histórico de velocidade da internet
* Backup e galeria de fotos e vídeos
* Backup com deduplicação e criptografia
* Servidor Git
* Agregador de feeds RSS
* Laboratório de segurança web
* Auditoria do servidor (logins, comandos, sudo)

O objetivo é construir uma infraestrutura de mídia pessoal utilizando **containers, volumes persistentes, organização de arquivos, automação, monitoramento, acesso remoto e serviços independentes**.

---

## INSTALADOR

O instalador é um único executável. Baixe a versão mais recente em
[Releases](https://github.com/DeathHapyness/self-hosted-media-server/releases),
coloque na raiz do repositório clonado e rode com `sudo`:

```bash
sudo ./instalador-linux-amd64
```

Antes de usar, leia:

[`docs/readme-instalador.md`](docs/readme-instalador.md)

Para entender exatamente o que o instalador faz e o que ele deliberadamente não faz:

[`docs/installer-actions.md`](docs/installer-actions.md)

O instalador também pode ser usado pelo navegador (modo web), útil em
servidores sem monitor. **O modo web não usa HTTPS**: use-o só na rede de casa.
Detalhes em [`docs/modo-web.md`](docs/modo-web.md).

---


## Serviços

| Serviço      | Função                                |       Porta | Documentação                                               |
| ------------ | ------------------------------------- | ----------: | ---------------------------------------------------------- |
| Jellyfin     | Filmes e séries                       |      `8096` | [docs/Jellyfin.md](docs/Jellyfin.md)                       |
| Navidrome    | Servidor de música                    |      `4533` | [docs/navidrome.md](docs/navidrome.md)                     |
| qBittorrent  | Gerenciamento de downloads            |      `8080` | [docs/qbittorrent.md](docs/qbittorrent.md)                 |
| Radarr       | Gerenciamento automático de filmes    |      `7878` | [docs/raddar.md](docs/raddar.md)                           |
| Sonarr       | Gerenciamento automático de séries    |      `8989` | [docs/sonarr.md](docs/sonarr.md)                           |
| Prowlarr     | Gerenciamento de indexadores          |      `9696` | [docs/prowlarr.md](docs/prowlarr.md)                       |
| Jellyseerr   | Catálogo e solicitações               |      `5055` | [docs/jellyseerr.md](docs/jellyseerr.md)                   |
| Prometheus   | Coleta e armazenamento de métricas    |      `9090` | [docs/monitoring.md](docs/monitoring.md)                   |
| Grafana      | Dashboards e visualização de métricas |      `3000` | [docs/monitoring.md](docs/monitoring.md)                   |
| Node Exporter | Métricas do host para o Prometheus   |      `9100` | [docs/monitoring.md](docs/monitoring.md)                   |
| cAdvisor     | Métricas dos containers               |      `8085` | [docs/monitoring.md](docs/monitoring.md)                   |
| Scrutiny     | Monitoramento S.M.A.R.T. dos discos   |      `8090` | [docs/scrutiny.md](docs/scrutiny.md)                       |
| AdGuard Home | DNS e bloqueio de anúncios            | `53 / 8181` | [docs/adguard.md](docs/adguard.md)                         |
| Dozzle       | Visualização de logs dos containers   |      `9999` | [docs/Dozzle.md](docs/Dozzle.md)                           |
| Dockge       | Gerenciamento de stacks Docker Compose|      `5557` | [docs/dockge.md](docs/dockge.md)                           |
| Filebrowser  | Gerenciamento de arquivos             |      `8082` | [docs/filebrowser.md](docs/filebrowser.md)                 |
| Homepage     | Dashboard dos serviços                |      `3001` | [docs/homepage.md](docs/homepage.md)                       |
| Tailscale    | VPN e acesso remoto privado           |           — | [docs/tailscale.md](docs/tailscale.md)                     |
| Gluetun      | VPN para o qBittorrent                |           — | [docs/gluetun-qbittorrent.md](docs/gluetun-qbittorrent.md) |
| spotDL       | Download manual de músicas            |         CLI | [docs/navidrome.md](docs/navidrome.md)                     |
| Mat2 Web     | Remoção de metadados de imagens e vídeos |  `8282` | [docs/MAT2 Web.md](docs/MAT2%20Web.md)                    |
| n8n          | Automação de workflows                |      `5678` | [docs/n8n.md](docs/n8n.md)                                  |
| Juice Shop   | Laboratório de segurança web (OWASP)  |      `3050` | [docs/juice-shop.md](docs/juice-shop.md)                    |
| ntopng       | Monitoramento de tráfego de rede      |      `3100` | [docs/ntopng.md](docs/ntopng.md)                            |
| Speedtest Tracker | Histórico de testes de velocidade|      `8765` | [docs/speedtest-tracker.md](docs/speedtest-tracker.md)      |
| LibreSpeed   | Servidor de teste de velocidade       |      `8111` | [docs/librespeed.md](docs/librespeed.md)                    |
| Kopia        | Backup com deduplicação e criptografia|     `51515` | [docs/kopia.md](docs/kopia.md)                              |
| Forgejo      | Servidor Git self-hosted              | `3044 / 222` | [docs/forgejo.md](docs/forgejo.md)                          |
| Glances      | Monitoramento de sistema em tempo real|     `61208` | [docs/glances.md](docs/glances.md)                          |
| Diun         | Notificação de novas versões de imagens Docker |           — | [docs/diun.md](docs/diun.md)                               |
| Immich       | Backup e galeria de fotos e vídeos    |      `2283` | [docs/immich.md](docs/immich.md)                            |
| Links Hub    | Página minimalista com seus sites favoritos |  `5000` | [docs/links-hub.md](docs/links-hub.md)                      |
| FreshRSS     | Agregador de feeds RSS                |      `8083` | [docs/freshrss.md](docs/freshrss.md)                        |
| Loger        | Auditoria do servidor (nativo, ativado por padrão) |   — | [docs/loger.md](docs/loger.md)                              |

> **Nota:** as portas acima são as portas externas definidas nos arquivos `docker-compose.yml` deste repositório. Nenhuma delas se repete entre os serviços.

> Vários serviços usam a mesma porta **interna** (por exemplo `3000` ou `8080`), por isso cada um foi mapeado para uma porta externa diferente. Ao adicionar um serviço novo, confira se a porta externa escolhida já não está em uso.

> Caso exista conflito, altere a porta externa no `docker-compose.yml`. A porta interna do container pode permanecer inalterada.


---

## Fluxo de mídia

### Filmes

```text
Jellyseerr
    │
    ▼
  Radarr
    │
    ▼
 Prowlarr
    │
    ▼
qBittorrent
    │
    ▼
/mnt/media/downloads
    │
    ▼
  Radarr
    │
    ▼
/mnt/media/filmes
    │
    ▼
 Jellyfin
```

## Requisitos

* CPU x86_64
* 4 GB de RAM ou mais
* SSD para o sistema e containers
* HD/SSD para armazenamento de mídia
* Conexão de rede local
* Linux
* Docker
* Docker Compose

Guia completo de instalação do Docker:

[docs/docker.md](docs/docker.md)

---

## Documentação

### Infraestrutura

* [Instalação do Docker](docs/docker.md)
* [Tailscale](docs/tailscale.md)
* [Troubleshooting](docs/troubleshooting.md)
* [Verificação da instalação (doctor)](docs/doctor.md)

### Mídia

* [Jellyfin](docs/Jellyfin.md)
* [Radarr](docs/raddar.md)
* [Sonarr](docs/sonarr.md)
* [Prowlarr](docs/prowlarr.md)
* [Jellyseerr](docs/jellyseerr.md)
* [Navidrome + spotDL](docs/navidrome.md)
* [qBittorrent](docs/qbittorrent.md)

### Monitoramento

* [Monitoring — Grafana + Prometheus](docs/monitoring.md)
* [Scrutiny](docs/scrutiny.md)
* [ntopng](docs/ntopng.md)
* [Speedtest Tracker](docs/speedtest-tracker.md)
* [LibreSpeed](docs/librespeed.md)
* [Glances](docs/glances.md)
* [Diun](docs/diun.md)
* [Loger — auditoria do servidor](docs/loger.md)

### Serviços

* [Homepage](docs/homepage.md)
* [Homepage — referência da pasta config/](docs/homepage-config.md)
* [AdGuard Home](docs/adguard.md)
* [Dozzle](docs/Dozzle.md)
* [Dockge](docs/dockge.md)
* [Filebrowser](docs/filebrowser.md)
* [Gluetun + qBittorrent](docs/gluetun-qbittorrent.md)
* [Forgejo](docs/forgejo.md)
* [Immich](docs/immich.md)
* [FreshRSS](docs/freshrss.md)
* [Links Hub](docs/links-hub.md)

### Ferramentas

* [Mat2 Web](docs/MAT2%20Web.md)
* [n8n](docs/n8n.md)
* [Juice Shop](docs/juice-shop.md)
* [Kopia](docs/kopia.md)

---

## Segurança

Evite expor diretamente serviços administrativos para a internet.

Serviços como:

```text
qBittorrent       → 8080
AdGuard Home      → 8181
Dozzle            → 9999
Dockge            → 5557
Filebrowser       → 8082
Homepage          → 3001
Radarr            → 7878
Sonarr            → 8989
Prowlarr          → 9696
Jellyseerr        → 5055
Prometheus        → 9090
Grafana           → 3000
Node Exporter     → 9100
cAdvisor          → 8085
Scrutiny          → 8090
Mat2 Web          → 8282
n8n               → 5678
Juice Shop        → 3050
ntopng            → 3100
Speedtest Tracker → 8765
LibreSpeed        → 8111
Kopia             → 51515
Forgejo           → 3044 / 222
Glances           → 61208
Immich            → 2283
FreshRSS          → 8083
Links Hub         → 5000
```

devem preferencialmente ser acessados através de:

* Tailscale
* VPN
* Reverse proxy com HTTPS
* Firewall
* Rede local

O Dozzle utiliza o socket Docker:

```text
/var/run/docker.sock
```

Portanto, o acesso ao Dozzle deve ser tratado com o mesmo cuidado dado ao acesso administrativo do Docker.

O Filebrowser possui acesso aos diretórios montados e pode realizar alterações nos arquivos. Proteja adequadamente o acesso ao serviço.

Radarr, Sonarr, Prowlarr e Jellyseerr também possuem acesso a APIs e/ou bibliotecas de mídia e devem ser protegidos adequadamente.

Nunca versionar:

```text
.env
*.env
*.key
*.pem
*.token
config/
data/
cache/
work/
*.db
*.sqlite
*.sqlite3
*.log
```

Também não devem ser versionados:

* Senhas
* Tokens
* API Keys
* Credenciais
* Bancos de dados
* Configurações privadas
* Mídia pessoal

---


## Aviso de responsabilidade

Este projeto é fornecido **"como está"**, exclusivamente para fins educacionais e de uso pessoal.

Os responsáveis por este projeto **não se responsabilizam por danos, perda de dados, falhas de hardware, problemas de software, indisponibilidade de serviços ou qualquer outro dano** que possa ocorrer durante a instalação, configuração ou utilização deste projeto.

Antes de executar qualquer script, comando ou alteração no sistema, recomenda-se:

* Realizar backup dos dados importantes.
* Verificar os comandos antes de executá-los.
* Confirmar as configurações de armazenamento e volumes.
* Utilizar o projeto em um ambiente de teste quando possível.
* Manter o sistema e os serviços atualizados.

A utilização deste projeto é de **inteira responsabilidade do usuário**.

Ao utilizar este projeto, o usuário reconhece que possui conhecimento suficiente para administrar seu próprio sistema e assume os riscos relacionados às alterações realizadas na máquina.


---

## ☕ Apoie o projeto

Este projeto é gratuito e open source. Se ele te ajudou a montar seu servidor ou te poupou algumas horas de configuração, considere me pagar um café. O apoio ajuda a manter o projeto ativo e a dedicar mais tempo a novos serviços e melhorias.

<a href="https://buymeacoffee.com/rique.dev"><img src="https://cdn.buymeacoffee.com/buttons/v2/default-yellow.png" alt="Buy Me a Coffee" width="200"></a>

---

## Licença

Este projeto é disponibilizado para fins educacionais e de uso pessoal.

Consulte o arquivo [`LICENSE`](LICENSE) para mais informações.

---

## Nota sobre contribuições assistidas por IA

O Claude aparece na lista de contribuidores deste repositório porque alguns commits foram registrados com sua participação durante o desenvolvimento. Essa indicação reflete apenas o histórico e a autoria técnica desses commits e não significa que o Claude seja mantenedor, proprietário ou colaborador humano do projeto.

Todas as decisões, revisões e responsabilidades relacionadas ao projeto permanecem sob responsabilidade do mantenedor do repositório.