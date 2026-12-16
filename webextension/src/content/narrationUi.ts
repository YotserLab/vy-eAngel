import type { TtsPlaybackState, TtsSettings } from './tts';

export interface NarrationCallbacks {
  onListen(): void;
  onPause(): void;
  onResume(): void;
  onStop(): void;
  onSettingsChange(settings: TtsSettings): void;
}

function button(label: string, action: () => void): HTMLButtonElement {
  const element = document.createElement('button');
  element.type = 'button';
  element.textContent = label;
  element.setAttribute('aria-label', label);
  element.addEventListener('click', action);
  return element;
}

export class NarrationControls {
  private readonly root: HTMLDivElement;
  private readonly summary: HTMLParagraphElement;
  private readonly status: HTMLParagraphElement;
  private readonly listen: HTMLButtonElement;
  private readonly pause: HTMLButtonElement;
  private readonly resume: HTMLButtonElement;
  private readonly stop: HTMLButtonElement;
  private readonly voiceSelect: HTMLSelectElement;
  private readonly rateInput: HTMLInputElement;
  private readonly pitchInput: HTMLInputElement;
  private readonly volumeInput: HTMLInputElement;
  private readonly closeButton: HTMLButtonElement;
  private readonly showButton: HTMLButtonElement;
  private settings: TtsSettings;

  constructor(
    container: HTMLElement,
    private readonly callbacks: NarrationCallbacks,
    initialSettings: TtsSettings,
  ) {
    this.settings = initialSettings;
    this.root = document.createElement('div');
    this.root.dataset.vyEangel = 'narration';
    this.root.style.background = '#17202a';
    this.root.style.color = '#ffffff';
    this.root.style.border = '2px solid #f4cf58';
    this.root.style.borderRadius = '10px';
    this.root.style.padding = '8px';
    this.root.style.maxWidth = '300px';
    this.root.style.font = '13px sans-serif';
    this.root.style.pointerEvents = 'auto';
    this.root.hidden = true;

    this.status = document.createElement('p');
    this.status.setAttribute('role', 'status');
    this.status.style.margin = '0 0 6px';

    this.summary = document.createElement('p');
    this.summary.style.margin = '0 0 8px';
    this.summary.style.maxHeight = '110px';
    this.summary.style.overflow = 'auto';

    this.listen = button('Ouvir resumo', () => this.callbacks.onListen());
    this.pause = button('Pausar', () => this.callbacks.onPause());
    this.resume = button('Continuar', () => this.callbacks.onResume());
    this.stop = button('Parar', () => this.callbacks.onStop());
    const row = document.createElement('div');
    row.style.display = 'flex';
    row.style.gap = '6px';
    row.style.flexWrap = 'wrap';
    row.append(this.listen, this.pause, this.resume, this.stop);

    const details = document.createElement('details');
    const summaryLabel = document.createElement('summary');
    summaryLabel.textContent = 'Voz e velocidade';
    details.appendChild(summaryLabel);

    this.voiceSelect = document.createElement('select');
    this.rateInput = document.createElement('input');
    this.pitchInput = document.createElement('input');
    this.volumeInput = document.createElement('input');
    details.append(
      this.field('Voz', this.voiceSelect),
      this.field('Velocidade', this.rateInput, 'range', 0.5, 2, 0.1),
      this.field('Tom', this.pitchInput, 'range', 0, 2, 0.1),
      this.field('Volume', this.volumeInput, 'range', 0, 1, 0.05),
    );

    this.closeButton = button('Fechar painel', () => this.closePanel());
    this.closeButton.style.marginTop = '6px';

    this.showButton = button('Mostrar narração', () => this.showPanel());
    this.showButton.hidden = true;
    this.showButton.style.marginTop = '6px';

    this.root.append(this.status, this.summary, row, details, this.closeButton);
    container.appendChild(this.root);
    container.appendChild(this.showButton);
    this.applySettings(initialSettings);
    this.setPlaybackState('idle');
  }

  private field(labelText: string, input: HTMLSelectElement | HTMLInputElement, type?: string, min?: number, max?: number, step?: number): HTMLLabelElement {
    const label = document.createElement('label');
    label.style.display = 'block';
    label.style.marginTop = '6px';
    label.textContent = labelText;
    if (input instanceof HTMLInputElement && type) {
      input.type = type;
      input.min = String(min);
      input.max = String(max);
      input.step = String(step);
    }
    input.style.display = 'block';
    input.style.width = '100%';
    input.addEventListener('change', () => this.emitSettings());
    label.appendChild(input);
    return label;
  }

  private emitSettings(): void {
    this.settings = {
      voiceName: this.voiceSelect.value || null,
      rate: Number(this.rateInput.value),
      pitch: Number(this.pitchInput.value),
      volume: Number(this.volumeInput.value),
    };
    // BRW-R08
    this.callbacks.onSettingsChange(this.settings);
  }

  applySettings(settings: TtsSettings): void {
    this.settings = settings;
    this.rateInput.value = String(settings.rate);
    this.pitchInput.value = String(settings.pitch);
    this.volumeInput.value = String(settings.volume);
    this.voiceSelect.value = settings.voiceName ?? '';
  }

  setVoices(voices: SpeechSynthesisVoice[]): void {
    this.voiceSelect.textContent = '';
    const automatic = document.createElement('option');
    automatic.value = '';
    automatic.textContent = 'Voz padrão do navegador';
    this.voiceSelect.appendChild(automatic);
    for (const voice of voices) {
      const option = document.createElement('option');
      option.value = voice.name;
      option.textContent = `${voice.name} (${voice.lang})`;
      this.voiceSelect.appendChild(option);
    }
    this.voiceSelect.value = this.settings.voiceName ?? '';
  }

  showSummary(text: string): void {
    // BRW-R15c uses textContent rather than HTML injection and native labelled controls.
    this.summary.textContent = text;
    this.status.textContent = 'Resumo disponível.';
    this.root.hidden = false;
    this.showButton.hidden = true;
    this.setPlaybackState('idle');
  }

  showListenAction(): void {
    // BRW-R09
    this.status.textContent = 'O navegador exige um gesto do usuário para iniciar a narração.';
    this.root.hidden = false;
    this.listen.hidden = false;
    this.listen.disabled = false;
    this.listen.focus();
  }

  showWarning(message: string): void {
    // TTS-R04c
    this.status.textContent = message;
    this.root.hidden = false;
  }

  showUnavailable(): void {
    this.status.textContent = 'Narração do navegador indisponível.';
    this.root.hidden = false;
  }

  setPlaybackState(state: TtsPlaybackState): void {
    this.pause.disabled = state !== 'speaking';
    this.resume.disabled = state !== 'paused';
    this.stop.disabled = state !== 'speaking' && state !== 'paused';
    this.listen.disabled = state === 'speaking' || state === 'paused';
  }

  // BRW-R08d
  closePanel(): void {
    this.root.hidden = true;
    this.showButton.hidden = false;
  }

  // BRW-R08d
  showPanel(): void {
    this.root.hidden = false;
    this.showButton.hidden = true;
  }

  get element(): HTMLDivElement {
    return this.root;
  }

  get showElement(): HTMLButtonElement {
    return this.showButton;
  }
}
