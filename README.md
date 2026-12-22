# vy-eAngel

![vy-eAngel em ação](screenshot1.png)

Anjo companheiro em vetor procedural para **desktop Linux** e **navegador (Chrome/Firefox)** — um mascote chibi que voa pela tela, reage ao mouse e traz alertas bíblicos de vigília por ociosidade e leitura acessível de artigos com narração em voz alta.

## Desktop pet (Linux e Windows)

Binário único em Go/Ebitengine, sem assets externos — o anjo é desenhado proceduralmente:

- voa, cai, anda, dorme e pode ser arrastado pela tela;
- pisca, olha para o cursor, acena em clique curto, faz expressão de surpresa ao ser arrastado e abre as asas ao cair;
- **alertas bíblicos por ociosidade**: trombeta e balão com mensagem após período ocioso (threshold 30/60/120s configurável no tray);
- tray com ativar/desativar alertas, frequência, testar alerta e copiar referência;
- sincronização manual de mensagens via HTTPS com cache validado;
- áudio de trombeta opcional (desativado por padrão), seleção de monitor, fallback de ociosidade X11, pouso experimental em janelas (X11);
- saída pelo tray ou **Ctrl + clique direito** (clique direito simples não fecha).

### Instalação

Baixe o binário na aba [Releases](https://github.com/YotserLab/vy-eAngel/releases):

**Linux** — `vy-eangel-linux-amd64`:

```sh
chmod +x vy-eangel-linux-amd64
./vy-eangel-linux-amd64
```

**Windows** — `vy-eangel-windows-amd64.zip`: descompacte e execute `vy-eangel-windows-amd64.exe`. No Windows a ociosidade usa a API nativa `GetLastInputInfo` e a cópia de referências usa PowerShell; o pouso em janelas (experimental) continua exclusivo do X11/Linux.

## Extensão de navegador (Chrome/Firefox)

Manifest V3 em TypeScript strict + Canvas 2D, com overlay isolado em shadow DOM:

- o mesmo anjo dentro das páginas web, com os movimentos possíveis no viewport;
- **extração readability automática** do artigo principal (sem formulários, senhas ou dados sensíveis);
- **resumo local** determinístico sem nenhuma API, ou **resumo + takeaways com IA** configurável (Gemini, Groq, OpenRouter, DeepSeek, OpenAI, Mistral ou endpoint OpenAI-compatible);
- **narração TTS do navegador** com detecção do idioma da página (fallback pt-BR), útil para acessibilidade/PcD;
- **voz neural externa opcional** — Azure Speech oficial ou endpoint OpenAI-compatible (ex.: edge-tts-proxy) para vozes como `pt-BR-FranciscaNeural` e `pt-BR-AntonioNeural`, com consentimento explícito e fallback para a voz local;
- atalhos **Alt+Shift+P** (play/pause) e **Alt+Shift+S** (parar);
- popup com controles por origem, teste de alerta, controles de narração e acesso às configurações;
- chaves de API nunca saem do background worker; texto original da página é descartado após o processamento.

### Instalação da extensão

1. Baixe `vy-eangel-extension-chrome.zip` (ou firefox) na aba [Releases](https://github.com/YotserLab/vy-eAngel/releases) e descompacte;
2. Chrome: abra `chrome://extensions`, ative o **modo desenvolvedor**, **Carregar sem compactação** e selecione a pasta descompactada;
3. Firefox: abra `about:debugging#/runtime/this-firefox`, **Carregar extensão temporária** e selecione o `manifest.json`.

## Compilando do zero

Requisitos: Go, Node.js/npm, make.

```sh
make build       # binário desktop em bin/vy-eangel
make build-windows  # bin/vy-eangel-windows-amd64.zip
make ext-build   # extensão em webextension/dist/{chrome,firefox}
make verify      # verificação completa: vet, testes, race, extensão e gates vy-spec
```

Outros targets: `make test`, `make race`, `make run` (roda no host via flatpak-spawn), `make ext-test`, `make spec`, `make clean`.

## Desenvolvimento orientado a spec

O projeto usa [vy-spec](../../IDEs/skills/vy-spec): todo comportamento relevante é regra verificável em `spec/` (7 domínios, 114 regras) rastreada para código e testes — `spec/SPEC.md` e `spec/DESIGN.md` são gerados a partir dela.

## Licença

MIT.
