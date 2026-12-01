# shutupandtype-x11

<p align="center">
  <img src="icon.png" alt="shutupandtype-x11" width="128" />
</p>

Press a hotkey to start recording from your mic. Press it again to stop. Audio is transcribed (OpenAI Whisper API or local `whisper-cli`) and copied to the clipboard.

| OS | Hotkey | Paste |
|----|--------|-------|
| Linux (X11) | **Ctrl+Shift+F12** | auto via Shift+Insert |
| macOS | **Ctrl+Shift+F12** | auto via Cmd+V |

## Installation

### From source

**Linux build dependencies:**

```sh
sudo apt install ffmpeg xclip xdotool imagemagick \
  libayatana-appindicator3-dev libgtk-3-dev
```

**macOS:**

```sh
brew install ffmpeg
# optional, for local STT:
brew install whisper-cpp
```

Then:

```sh
CGO_ENABLED=1 go install github.com/harnyk/shutupandtype-x11@latest
```

### macOS app (no Terminal)

Build a menu-bar `.app` into `~/Applications`:

```sh
task app:open
```

Or: `task app` then open **ShutUpAndType** from Spotlight / Launchpad.

Grant **Accessibility** and **Microphone** to **ShutUpAndType** (not Terminal) in System Settings → Privacy & Security. Login Items can also start it at login.


## Configuration

Create `~/.config/shutupandtype/config.yaml`:

```yaml
backend: openai          # openai | whisper
openai_api_key: "sk-..."
openai_model_stt: "gpt-4o-mini-transcribe"
timeout: "90s"

# when backend: whisper
whisper_bin: whisper-cli
whisper_model: ~/.config/shutupandtype/models/ggml-small-q5_1.bin
whisper_language: ru     # empty = auto-detect; set ru/en only if you always speak that language
```

| Key | Default | Description |
|-----|---------|-------------|
| `backend` | `openai` | `openai` or `whisper` (local whisper.cpp CLI) |
| `openai_api_key` | — | Required when `backend: openai` |
| `openai_model_stt` | `gpt-4o-mini-transcribe` | OpenAI STT model (`whisper-1`, `gpt-4o-transcribe` also work) |
| `timeout` | `90s` | Auto-stop recording after this duration |
| `whisper_bin` | `whisper-cli` | Path or name of whisper.cpp CLI |
| `whisper_model` | — | Path to ggml model (required for whisper) |
| `whisper_language` | empty | Passed as `-l` to whisper-cli; empty means `auto`. Do not omit — whisper-cli’s own default is `en`, which turns non-English into “(speaking in foreign language)” |
| `smart_mode` | `false` | Tray-toggleable; LLM post-process after STT |
| `smart_llm_base_url` | `https://api.openai.com/v1` | OpenAI-compatible API root (includes `/v1`) |
| `smart_llm_api_key` | empty | Bearer token for smart mode; falls back to `openai_api_key` |
| `smart_llm_model` | `gpt-4.1` | Chat completions model id for your endpoint |
| `screen_context` | `false` | Tray-toggleable; send active window screenshot to a vision LLM to prime STT |
| `screen_context_base_url` | `smart_llm_base_url` | OpenAI-compatible API root for the vision model |
| `screen_context_api_key` | `smart_llm_api_key` | Bearer token for the vision model (then `openai_api_key`) |
| `screen_context_model` | `smart_llm_model` | Vision-capable chat completions model id |
| `screen_context_wait` | `3s` | After recording stops, max wait for screen context before transcribing without it |

### Smart mode

When **Smart mode** is enabled (tray menu checkbox; persisted in config), each transcript is sent to an **OpenAI-compatible** `POST …/chat/completions` endpoint to fix obvious recognition errors, punctuation and capitalization (language and meaning are preserved). You can use OpenAI or any compatible server (local LM Studio, Groq, etc.) via `smart_llm_base_url`.

**Privacy:** while smart mode is on, the **full transcript** is sent to whatever host you configure—not only OpenAI.

On macOS and Linux (with `notify-send`), **errors** and successfully **typed text** also appear as short system notifications; other steps stay in the log and menu bar tooltip (tooltip shows on hover only).

Example (local compatible server):

```yaml
smart_mode: true
smart_llm_base_url: http://127.0.0.1:1234/v1
smart_llm_model: your-model-id
# smart_llm_api_key: "..."   # optional if openai_api_key is set
```

### Screen context

When **Screen context** is enabled (tray menu checkbox; persisted in config), pressing the hotkey also captures a screenshot of the **active window** and sends it to a vision-capable model at `screen_context_base_url`. The model returns the terms you are likely to dictate (names, project and technical terms, topic words), which are passed to the recognizer as a prompt (`--prompt` for whisper-cli, `prompt` for the OpenAI API). This runs in parallel with recording; if the answer is not ready within `screen_context_wait` after you stop, the dictation is transcribed without it. Any failure is logged and ignored.

Base URL, API key and model default to the smart-mode values and can be set separately (e.g. a cloud vision model with a local corrector). The model must accept images.

**Privacy:** the **screenshot of whatever window is active** (chats, terminals, possibly secrets on screen) is sent to the configured host. Point `screen_context_base_url` at a local OpenAI-compatible server to keep it on your machine. Screenshots are temporary files deleted right after use.

Requirements: Linux needs `xdotool` and ImageMagick (`import`). macOS needs the **Screen Recording** permission (System Settings → Privacy & Security → Screen Recording).

### Glossary

`~/.config/shutupandtype/glossary.txt` (next to `config.yaml`) holds terms you often say that recognition gets wrong: jargon, product and project names, people's names. It is created on first start as a template with commented examples and **no active terms** — the app has no built-in vocabulary. One term or phrase per line, spelled as it should appear; `#` comments and blank lines are ignored. You can ask an LLM agent to fill it.

The file is re-read on every dictation. Terms prime the recognizer (the first ones that fit into ~200 characters of the prompt, so put important terms first) and are passed in full to the smart corrector.

**Dictating in several languages:** prefer terms spelled the same in every language (`Terraform`, `ASP.NET`, product codes). For names or words spelled differently per language, add each form on its own line (`Анна Петровна` and `Anna Petrovna`). One-language words (slang such as "замёрджить") can leak into sentences in another language, because the corrector may apply them anywhere.

**Recognizer language:** the glossary and screen context are passed to the recognizer as a prompt. `whisper-1` and local whisper.cpp treat the prompt as preceding speech and may switch to its language — e.g. translate English speech into Russian when the glossary is mostly Cyrillic. The default `gpt-4o-mini-transcribe` keeps the spoken language. With whisper.cpp, set `whisper_language` if you always speak one language.

The `--timeout` flag overrides the config value at runtime:

```sh
shutupandtype-x11 --timeout 2m
```

### Local whisper model

Download a multilingual ggml model (example: small q5_1) into `~/.config/shutupandtype/models/` and set `whisper_model`. Russian works with multilingual models (avoid `*.en` variants).

## Usage

```sh
shutupandtype-x11
```

- Press the hotkey → recording starts (tray turns red)
- Press again → recording stops, transcription begins (tray turns amber)
- Text is copied to the clipboard and auto-pasted into the focused app; tray turns green
- Tray returns to gray after a few seconds
