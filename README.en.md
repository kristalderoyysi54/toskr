<div align="center">

<img src="native/resources/icon.png" alt="Toskr" width="128" height="128" />

# Toskr

**An AI message relay**

Collect text and images from different apps, organize and review privacy, then paste them into your current AI input.

[Website](https://toskr.kaibin.me/) · [Download the latest release](https://github.com/kristalderoyysi54/toskr/releases/latest) · [简体中文](README.md) · English

<img src="https://img.shields.io/badge/macOS-13%2B-000000?logo=apple&logoColor=white" alt="macOS 13+" />
<img src="https://img.shields.io/badge/Apple%20Silicon-Intel-555555" alt="Apple Silicon · Intel" />

</div>

> **Text and images from source apps** → **Collect, organize, and review privacy in Toskr** → **Your current AI input**

> The app UI is available in English and Simplified Chinese. It follows your macOS language by default; switch it in Settings → Window & theme → Language.

Customize auto-submit per target app — `⌘ Enter` pastes and delivers in one step.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/readme/toskr-flow-en-light.webp" />
    <img src="docs/assets/readme/toskr-flow-en.webp" alt="Content from source apps is ordered and privacy-checked in Toskr, then delivered at once to AI apps such as ChatGPT, Claude and DeepSeek" width="100%" />
  </picture>
</p>

## Three steps

1. **Collect** Select text and double-tap `⇧ Shift`. Copied text and images also appear in Clipboard History.
2. **Prepare** Select one or more cards, change their order, and group them for this delivery. Review sensitive text or images when needed.
3. **Paste** Focus the destination input, open Toskr, and press `⌘ Enter`. Toskr returns to that app and pastes the content; for apps with auto-submit enabled, it presses Enter for you as well.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/readme/toskr-showcase-en-light.webp" />
    <img src="docs/assets/readme/toskr-showcase-en.webp" alt="Toskr clipboard history, multi-card sending from notes, and the Today timeline" width="100%" />
  </picture>
</p>

<p align="center"><sub>Clipboard history · card-based preparation · task reminders</sub></p>

## Core capabilities

- **Collect across apps** Capture selected text from any app and retrieve copied text and images from Clipboard History
- **Prepare several items together** Select text and image cards and group them, in their current order, into one delivery
- **Review sensitive text before pasting** Locally detect supported emails, IP addresses, phone numbers, secrets, and other sensitive text, then replace it when needed
- **Mask sensitive text in images** Use local OCR to find supported regions and mask them on a generated sending copy while keeping the original unchanged
- **Compare before sending** Original on the left, what will be sent on the right, aligned line by line with replacements marked; restore or keep each one in the same window
- **Encrypted local storage** Notes, images, and message records are written with AES-256-GCM. The key stays in the macOS login keychain, so other apps cannot read or tamper with those files

## Useful extras

- **Clipboard History** Keeps copied items for 30 days by default and can be paused at any time. Text in copied images is searchable, and items containing API keys or tokens are deleted after 10 minutes unless you change that
- **Paste as…** `⌥ Enter` on a clip to send or copy it as a code block, a quote with its source, plain text, and more; the original stays unchanged
- **Region screenshots** `⌃ ⌥ A` to capture and annotate, with scrolling capture, pin-to-screen, text recognition, and one-click redaction of detected sensitive text; on-device Chinese–English translation on macOS 15 and later
- **Notes and tasks** Keeps prompts, references, and follow-ups in groups, with due reminders while Toskr is running; optional two-way sync with Reminders and calendar events on Today
- **Prompt templates** Send selected cards with a template, with suggestions for the current target app
- **Command palette** `⌘ K` to run actions or search cards and tasks
- **Panel docking** Pins to the right or bottom edge, with optional left or right companion mode
- **Opt-in extensions** The message workspace, secret text, subscription reminders, and AI assistant are off by default

## Fusion

Put the AI apps, terminals, and editors you are using into one frame. Start it from the Fusion icon at the right of the target row in the main panel.

- **Switching** Click an icon in the left rail, or hold `⌘` to show numbers and press `⌘ 1-9`. The window overview shows everything at once, up to 16 windows
- **Split and focus mode** Line up as many as 5 windows, or give the main window most of the space and keep the others as thumbnails
- **Task status** Left rail icons show whether Claude, Codex, Alma, Antigravity, and terminals are running or done
- **Window sets** Save the current windows under a name, then open or switch to them in one step
- **Notes alongside** Place notes beside your windows, or send them straight from the right rail
- **Region alerts** Select an area to keep watching; when its text meets a condition, Toskr pastes notes, presses keys, or sends a push to your phone

When you leave Fusion, every window returns to its original position and size.

## Important boundaries

- Toskr identifies the target app, not a specific conversation, window, or browser tab; only in Fusion does it target the current window. Check the current input before pasting.
- Image OCR handles supported sensitive text only. It does not detect faces, QR codes, or every kind of visual private information.
- Core records and privacy processing are local by default, with no account system or telemetry. Optional AI, remote images, link summaries, exchange rates, and update checks may use the network.
- Clipboard capture and task reminders work only while Toskr is running.
- Encrypted storage stops other apps from reading or tampering with data files offline. It does not stop memory-level inspection on an unlocked machine. Exported backups are encrypted. With a backup password, they open on another Mac and still work if the Keychain key is lost. Without one, they open only on the Mac that made them. A forgotten backup password can't be recovered.

## Install

Requires **macOS 13 or later**, on Apple Silicon or Intel.

1. Download the `.dmg` from the [latest release](https://github.com/kristalderoyysi54/toskr/releases/latest) and drag it into `Applications`.
2. Allow the first launch by hand. Toskr is self-signed, so macOS blocks it at first:
   - Double-click the app once, then click **Done** in the warning
   - Open System Settings → Privacy & Security and scroll down to Security
   - Click **Open Anyway** and enter your login password if asked
   - On macOS 13 and 14 you can also right-click the app and choose **Open**
3. Follow the guide in System Settings → Privacy & Security and grant both permissions.
   - **Accessibility** reads selected text, returns to the target app, and performs the paste
   - **Input Monitoring** detects the global double-tap `⇧ Shift` gesture

Auto-update is built in. You can also check manually in Settings → Help & updates → About.

## Shortcuts

| Keys | Action |
| --- | --- |
| Double-tap `⇧ Shift` | With selected text, collect it in Toskr; without a selection, toggle the panel |
| `⌘ Enter` / `⌘ 1-9` | Paste selected cards / quickly paste the Nth card |
| `⌘ F` · `Esc` | Search · dismiss layer by layer |
| `⇧ ⌘ C` | Toggle the panel |
| `⌥ Enter` | Paste the current clip as another format |
| `⌘ K` | Command palette |
| `⌃ ⌥ A` | Region screenshot |
| Hold `⌥ Option` | Open the full shortcut reference |

## Credits & License

Inspired by [shadcn](https://github.com/shadcn)'s Copper. Thanks to early user cyberBetty for valuable suggestions. Pinyin search uses readings from [go-pinyin](https://github.com/mozillazg/go-pinyin) and matching rules adapted from [Quiet](https://github.com/s1dashu/quiet-md), both under the MIT License. [Apache License 2.0](LICENSE)
