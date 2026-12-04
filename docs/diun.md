# 🔔 Diun

O **Diun** (*Docker Image Update Notifier*) verifica periodicamente os registries e avisa quando existe uma nova versão das imagens usadas pelos seus containers. Ele **não atualiza nada sozinho** — apenas notifica, e você decide quando fazer `docker compose pull`.

## 📁 Estrutura

```text
diun/
└── docker-compose.yml
```

Dados persistentes (banco com o histórico de tags já vistas):

```text
/opt/media-server/diun/data
```

O instalador cria essa pasta automaticamente.

## Docker Compose

```yaml
services:
  diun:
    image: crazymax/diun:latest
    container_name: diun
    command: serve
    restart: unless-stopped

    environment:
      - TZ=America/Sao_Paulo
      - LOG_LEVEL=info
      - DIUN_WATCH_WORKERS=10
      - DIUN_WATCH_SCHEDULE=0 */6 * * *
      - DIUN_WATCH_JITTER=30s
      - DIUN_WATCH_FIRSTCHECKNOTIF=false
      - DIUN_PROVIDERS_DOCKER=true
      - DIUN_PROVIDERS_DOCKER_WATCHBYDEFAULT=true

    volumes:
      - ${DATA_DIR:-/opt/media-server}/diun/data:/data
      - /var/run/docker.sock:/var/run/docker.sock:ro
```

* `command: serve` — mantém o Diun rodando em segundo plano, executando as verificações no agendamento.
* `DIUN_WATCH_SCHEDULE` — expressão cron das verificações. O padrão `0 */6 * * *` verifica a cada 6 horas.
* `DIUN_WATCH_JITTER` — atraso aleatório somado ao agendamento, para não bater no registry sempre no mesmo segundo.
* `DIUN_WATCH_FIRSTCHECKNOTIF=false` — não notifica na primeira verificação (evita uma enxurrada de avisos ao instalar).
* `DIUN_PROVIDERS_DOCKER=true` — descobre as imagens lendo os containers do Docker.
* `DIUN_PROVIDERS_DOCKER_WATCHBYDEFAULT=true` — monitora **todos** os containers, sem precisar de label.
* `/var/run/docker.sock:ro` — acesso somente leitura ao socket do Docker.

O Diun **não expõe porta** e não tem interface web.

## Iniciar

```bash
cd diun
docker compose up -d
```

Verificar:

```bash
docker compose ps
```

## 🔔 Receber notificações

Sem nenhum notificador configurado, o Diun apenas escreve os avisos no log (visível no [Dozzle](Dozzle.md)). Para receber alertas, adicione variáveis na seção `environment` do compose.

**ntfy**

```yaml
      - DIUN_NOTIF_NTFY_ENDPOINT=https://ntfy.sh
      - DIUN_NOTIF_NTFY_TOPIC=um-topico-dificil-de-adivinhar
```

**Discord**

```yaml
      - DIUN_NOTIF_DISCORD_WEBHOOKURL=https://discord.com/api/webhooks/ID/TOKEN
```

**Telegram**

```yaml
      - DIUN_NOTIF_TELEGRAM_TOKEN=123456:ABC-DEF
      - DIUN_NOTIF_TELEGRAM_CHATIDS=123456789
```

**Webhook genérico**

```yaml
      - DIUN_NOTIF_WEBHOOK_ENDPOINT=http://servidor/hook
      - DIUN_NOTIF_WEBHOOK_METHOD=POST
```

Depois de editar, aplique:

```bash
docker compose up -d
```

> Tokens e webhooks são segredos. Se for versionar o compose, mova-os para um arquivo `.env` (que não deve ir para o repositório).

## 🎯 Escolher o que monitorar

Para monitorar só os containers que você marcar, troque no compose:

```yaml
      - DIUN_PROVIDERS_DOCKER_WATCHBYDEFAULT=false
```

E adicione o label no compose do serviço desejado:

```yaml
    labels:
      - diun.enable=true
```

Para **ignorar** um container específico com `WATCHBYDEFAULT=true`:

```yaml
    labels:
      - diun.enable=false
```

## 🐳 Gerenciamento

Verificar o container:

```bash
docker ps --filter name=diun
```

Ver logs (mostra as verificações e as imagens com atualização):

```bash
docker logs diun
```

Forçar uma verificação agora, sem esperar o agendamento (o Diun verifica ao iniciar):

```bash
docker restart diun
```

Listar as imagens já conhecidas pelo Diun:

```bash
docker exec diun diun image list
```

Reiniciar:

```bash
docker compose restart
```

Parar:

```bash
docker compose down
```

Atualizar o próprio Diun:

```bash
docker compose pull
docker compose up -d
```

## 🔒 Segurança

* O Diun não abre porta, então não há painel para expor.
* O acesso ao socket do Docker é somente leitura (`:ro`), mas ainda revela a lista de containers e imagens do host — trate o container com o mesmo cuidado dos demais que usam o socket.
* Mantenha tokens de notificação fora do repositório.

## 📚 Referências

* [Repositório oficial do Diun](https://github.com/crazy-max/diun)
* [Documentação oficial](https://crazymax.dev/diun/)
