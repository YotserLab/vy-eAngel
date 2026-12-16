import { getBrowserApi, type BrowserApi } from '../lib/browserApi';
import {
  initialModelForProvider,
  loadAiProviderConfig,
  saveAiProviderConfig,
  validateAiConfigInput,
  type AiProviderConfigInput,
} from '../lib/aiConfig';
import { aiProviderPresets, aiProviderIds, isAiProviderId, type AiProviderId } from '../lib/providers';
import { loadExternalTtsConfig, saveExternalTtsConfig, validateExternalTtsInput, type ExternalTtsConfigInput } from '../lib/ttsConfig';
import { aiTestConnectionMessageType, ttsTestConnectionMessageType, type AiTestConnectionResult, type TtsTestConnectionResult } from '../lib/protocol';

type ErrorField = 'provider' | 'model' | 'endpoint' | 'keyStorage' | 'apiKey' | 'privacyAcknowledged';

interface OptionsElements {
  form: HTMLFormElement;
  provider: HTMLSelectElement;
  model: HTMLInputElement;
  endpoint: HTMLInputElement;
  endpointField: HTMLLabelElement;
  apiKey: HTMLInputElement;
  enabled: HTMLInputElement;
  privacy: HTMLInputElement;
  helpLink: HTMLAnchorElement;
  helpSteps: HTMLOListElement;
  errors: Record<ErrorField, HTMLParagraphElement>;
  save: HTMLButtonElement;
  test: HTMLButtonElement;
  status: HTMLParagraphElement;
}

function textElement<K extends keyof HTMLElementTagNameMap>(tag: K, text: string): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag);
  element.textContent = text;
  return element;
}

function input(type: string, name: string): HTMLInputElement {
  const element = document.createElement('input');
  element.type = type;
  element.name = name;
  return element;
}

function field(labelText: string, control: HTMLElement): HTMLLabelElement {
  const label = document.createElement('label');
  label.style.display = 'block';
  label.style.marginTop = '10px';
  label.textContent = labelText;
  control.style.display = 'block';
  control.style.marginTop = '4px';
  label.appendChild(control);
  return label;
}

function errorParagraph(): HTMLParagraphElement {
  const error = document.createElement('p');
  error.style.color = '#8c1d18';
  error.style.margin = '3px 0 0';
  error.setAttribute('role', 'alert');
  return error;
}

function radio(name: string, value: string, labelText: string): HTMLLabelElement {
  const label = document.createElement('label');
  label.style.display = 'block';
  const control = input('radio', name);
  control.value = value;
  label.append(control, ` ${labelText}`);
  return label;
}

export interface TtsSectionElements {
  providerKind: HTMLSelectElement;
  endpoint: HTMLInputElement;
  endpointField: HTMLLabelElement;
  region: HTMLInputElement;
  regionField: HTMLLabelElement;
  model: HTMLInputElement;
  voice: HTMLInputElement;
  apiKey: HTMLInputElement;
  enabled: HTMLInputElement;
  consent: HTMLInputElement;
  save: HTMLButtonElement;
  test: HTMLButtonElement;
  status: HTMLParagraphElement;
  errors: Record<'providerKind' | 'endpoint' | 'region' | 'voice' | 'keyStorage' | 'apiKey' | 'consented', HTMLParagraphElement>;
}

function buildTtsSection(): { section: HTMLElement; elements: TtsSectionElements } {
  const section = document.createElement('section');
  section.style.maxWidth = '680px';
  section.style.font = '15px sans-serif';
  section.style.marginTop = '24px';
  section.style.borderTop = '1px solid #cccccc';

  const title = textElement('h2', 'Voz neural externa (opcional)');
  const explanation = textElement(
    'p',
    'Use vozes naturais como pt-BR-FranciscaNeural ou pt-BR-AntonioNeural através de um endpoint OpenAI-compatible (ex.: edge-tts-proxy) ou da assinatura oficial Azure Speech. Desativado por padrão: sem configuração, a narração usa a voz do navegador.',
  );

  const providerKind = document.createElement('select');
  providerKind.name = 'ttsProviderKind';
  for (const [value, label] of [['openai-speech', 'Endpoint OpenAI-compatible (edge-tts-proxy e similares)'], ['azure-speech', 'Azure Speech oficial (Microsoft)']] as const) {
    const option = document.createElement('option');
    option.value = value;
    option.textContent = label;
    providerKind.appendChild(option);
  }

  const endpoint = input('url', 'ttsEndpoint');
  endpoint.placeholder = 'https://seu-tts.example.com/v1/audio/speech';
  const endpointField = field('Endpoint HTTPS de áudio', endpoint);
  const region = input('text', 'ttsRegion');
  region.placeholder = 'ex.: brazilsouth';
  const regionField = field('Região Azure', region);
  regionField.hidden = true;

  const model = input('text', 'ttsModel');
  model.placeholder = 'opcional, ex.: tts-1';
  const voice = input('text', 'ttsVoice');
  voice.placeholder = 'pt-BR-FranciscaNeural';

  const apiKey = input('password', 'ttsApiKey');
  apiKey.autocomplete = 'off';
  apiKey.placeholder = 'Chave do serviço de voz (se exigida)';

  const enabled = input('checkbox', 'ttsEnabled');
  const enabledLabel = document.createElement('label');
  enabledLabel.style.display = 'block';
  enabledLabel.style.marginTop = '10px';
  enabledLabel.append(enabled, ' Usar voz neural externa na narração');

  const consent = input('checkbox', 'ttsConsented');
  const consentLabel = document.createElement('label');
  consentLabel.style.display = 'block';
  consentLabel.style.marginTop = '10px';
  consentLabel.append(consent, ' Entendo que o texto narrado será enviado ao serviço de voz configurado.');

  const storageLegend = textElement('p', 'Armazenamento da chave de voz:');
  const storageLocal = radio('ttsKeyStorage', 'local', 'Somente este navegador (local)');
  const storageSync = radio('ttsKeyStorage', 'sync', 'Sincronizar com minha conta do navegador');

  const errors = {
    providerKind: errorParagraph(),
    endpoint: errorParagraph(),
    region: errorParagraph(),
    voice: errorParagraph(),
    keyStorage: errorParagraph(),
    apiKey: errorParagraph(),
    consented: errorParagraph(),
  };

  const save = document.createElement('button');
  save.type = 'button';
  save.textContent = 'Salvar configuração de voz';
  const test = document.createElement('button');
  test.type = 'button';
  test.textContent = 'Salvar e testar voz';
  const actions = document.createElement('div');
  actions.style.display = 'flex';
  actions.style.gap = '8px';
  actions.style.marginTop = '12px';
  actions.append(save, test);

  const status = document.createElement('p');
  status.setAttribute('role', 'status');

  section.append(
    title,
    explanation,
    field('Tipo de serviço', providerKind),
    errors.providerKind,
    endpointField,
    errors.endpoint,
    regionField,
    errors.region,
    field('Modelo (opcional)', model),
    field('Voz neural', voice),
    errors.voice,
    field('Chave do serviço de voz', apiKey),
    errors.apiKey,
    storageLegend,
    storageLocal,
    storageSync,
    errors.keyStorage,
    consentLabel,
    errors.consented,
    enabledLabel,
    actions,
    status,
  );
  return { section, elements: { providerKind, endpoint, endpointField, region, regionField, model, voice, apiKey, enabled, consent, save, test, status, errors } };
}

function buildElements(root: HTMLElement): OptionsElements {
  const form = document.createElement('form');
  form.noValidate = true;
  form.style.maxWidth = '680px';
  form.style.font = '15px sans-serif';

  const title = textElement('h1', 'Configurar IA do vy-eAngel');
  const explanation = textElement(
    'p',
    'Configure um provedor OpenAI-compatible para gerar resumo e takeaways da página. A chave não é salva neste formulário nem enviada para páginas web.',
  );

  const provider = document.createElement('select');
  provider.name = 'provider';
  for (const id of aiProviderIds) {
    const option = document.createElement('option');
    option.value = id;
    option.textContent = aiProviderPresets[id].label;
    provider.appendChild(option);
  }
  const custom = document.createElement('option');
  custom.value = 'custom';
  custom.textContent = 'Endpoint OpenAI-compatible personalizado';
  provider.appendChild(custom);
  provider.value = 'openai';

  const model = input('text', 'model');
  model.value = initialModelForProvider('openai');
  const endpoint = input('url', 'endpoint');
  endpoint.placeholder = 'https://seu-endpoint.example.com/v1/chat/completions';
  const endpointField = field('Endpoint HTTPS personalizado', endpoint);
  endpointField.hidden = true;

  const apiKey = input('password', 'apiKey');
  apiKey.autocomplete = 'off';
  apiKey.placeholder = 'Digite uma nova chave para salvar';

  const enabled = input('checkbox', 'enabled');
  enabled.checked = true;
  const enabledLabel = document.createElement('label');
  enabledLabel.style.display = 'block';
  enabledLabel.style.marginTop = '10px';
  enabledLabel.append(enabled, ' Habilitar resumos automáticos por IA');

  const privacy = input('checkbox', 'privacyAcknowledged');
  const privacyLabel = document.createElement('label');
  privacyLabel.style.display = 'block';
  privacyLabel.style.marginTop = '10px';
  privacyLabel.append(privacy, ' Entendo que o texto extraído do artigo será enviado ao provedor de IA selecionado.');

  const storageLegend = textElement('p', 'Armazenamento da chave:');
  const storageLocal = radio('keyStorage', 'local', 'Somente este navegador (local)');
  const storageSync = radio('keyStorage', 'sync', 'Sincronizar com minha conta do navegador');

  const helpLink = document.createElement('a');
  helpLink.target = '_blank';
  helpLink.rel = 'noopener noreferrer';
  helpLink.textContent = 'Abrir página para criar chave';
  const helpSteps = document.createElement('ol');

  const errors: Record<ErrorField, HTMLParagraphElement> = {
    provider: errorParagraph(),
    model: errorParagraph(),
    endpoint: errorParagraph(),
    keyStorage: errorParagraph(),
    apiKey: errorParagraph(),
    privacyAcknowledged: errorParagraph(),
  };

  const save = document.createElement('button');
  save.type = 'submit';
  save.textContent = 'Salvar configuração';
  const test = document.createElement('button');
  test.type = 'button';
  test.textContent = 'Salvar e testar conexão';
  const actions = document.createElement('div');
  actions.style.display = 'flex';
  actions.style.gap = '8px';
  actions.style.marginTop = '12px';
  actions.append(save, test);

  const status = document.createElement('p');
  status.setAttribute('role', 'status');

  form.append(
    title,
    explanation,
    field('Provedor', provider),
    errors.provider,
    field('Modelo', model),
    errors.model,
    endpointField,
    errors.endpoint,
    helpLink,
    helpSteps,
    field('Chave de API', apiKey),
    errors.apiKey,
    storageLegend,
    storageLocal,
    storageSync,
    errors.keyStorage,
    privacyLabel,
    errors.privacyAcknowledged,
    enabledLabel,
    actions,
    status,
  );
  root.appendChild(form);
  return { form, provider, model, endpoint, endpointField, apiKey, enabled, privacy, helpLink, helpSteps, errors, save, test, status };
}

export class OptionsController {
  private busy = false;

  constructor(private readonly root: HTMLElement, private readonly api: BrowserApi) {
    this.elements = buildElements(root);
    const ttsSection = buildTtsSection();
    root.appendChild(ttsSection.section);
    this.tts = ttsSection.elements;
    this.tts.providerKind.addEventListener('change', () => this.updateTtsVisibility());
    this.tts.save.addEventListener('click', () => void this.submitTts(false));
    this.tts.test.addEventListener('click', () => void this.submitTts(true));
    void this.loadTts();
    this.elements.provider.addEventListener('change', () => this.updateProviderHelp());
    this.elements.form.addEventListener('submit', (event) => {
      event.preventDefault();
      void this.submit(false);
    });
    this.elements.test.addEventListener('click', () => void this.submit(true));
    this.updateProviderHelp();
    void this.load();
  }

  private readonly elements: OptionsElements;

  get isBusy(): boolean {
    return this.busy;
  }

  private updateProviderHelp(): void {
    const provider = this.providerValue();
    this.elements.endpointField.hidden = provider !== 'custom';
    if (provider !== 'custom') {
      const preset = aiProviderPresets[provider];
      this.elements.helpLink.href = preset.keyHelpUrl;
      this.elements.helpSteps.textContent = '';
      // BRW-R11
      for (const step of preset.keyHelpSteps) {
        this.elements.helpSteps.appendChild(textElement('li', step));
      }
      if (!this.elements.model.value || this.elements.model.value === initialModelForProvider(this.previousProvider)) {
        this.elements.model.value = preset.defaultModel;
      }
    } else {
      this.elements.helpLink.removeAttribute('href');
      this.elements.helpSteps.textContent = '';
      this.elements.helpSteps.appendChild(textElement('li', 'Use a documentação do seu provedor OpenAI-compatible para criar uma chave.'));
    }
    this.previousProvider = provider;
  }

  private previousProvider: AiProviderId = 'openai';

  private providerValue(): AiProviderId {
    return isAiProviderId(this.elements.provider.value) ? this.elements.provider.value : 'openai';
  }

  private storageValue(): string | null {
    return this.elements.form.querySelector<HTMLInputElement>('input[name="keyStorage"]:checked')?.value ?? null;
  }

  private collectInput(): AiProviderConfigInput {
    return {
      provider: this.elements.provider.value,
      model: this.elements.model.value,
      endpoint: this.elements.endpoint.value,
      keyStorage: this.storageValue(),
      enabled: this.elements.enabled.checked,
      privacyAcknowledged: this.elements.privacy.checked,
      apiKey: this.elements.apiKey.value,
    };
  }

  private showErrors(errors: ReturnType<typeof validateAiConfigInput>['errors']): void {
    for (const key of Object.keys(this.elements.errors) as ErrorField[]) {
      const message = errors[key] ?? '';
      this.elements.errors[key].textContent = message;
      const control = key === 'keyStorage' || key === 'privacyAcknowledged' ? null : this.elements[key as 'model'];
      control?.setAttribute('aria-invalid', message ? 'true' : 'false');
    }
  }

  async submit(testConnection: boolean): Promise<void> {
    // BRW-R15b
    if (this.busy) {
      return;
    }
    this.busy = true;
    this.elements.save.disabled = true;
    this.elements.test.disabled = true;
    try {
      const validation = validateAiConfigInput(this.collectInput());
      this.showErrors(validation.errors);
      this.elements.status.textContent = '';
      if (!validation.valid) {
        this.elements.status.textContent = 'Corrija os campos indicados.';
        return;
      }

      await saveAiProviderConfig(this.api, this.collectInput());
      // BRW-R12
      this.elements.apiKey.value = '';
      if (!testConnection) {
        this.elements.status.textContent = 'Configuração salva.';
        return;
      }

      this.elements.status.textContent = 'Testando conexão…';
      const response = await this.api.runtime.sendMessage({ type: aiTestConnectionMessageType }) as AiTestConnectionResult | undefined;
      // BRW-R15d
      this.elements.status.textContent = response?.ok
        ? 'Conexão com o provedor confirmada.'
        : `Não foi possível confirmar a conexão: ${response?.error ?? 'sem resposta do serviço em segundo plano'}`;
    } finally {
      this.busy = false;
      this.elements.save.disabled = false;
      this.elements.test.disabled = false;
    }
  }

  private readonly tts: TtsSectionElements;
  private ttsBusy = false;

  private updateTtsVisibility(): void {
    const azure = this.tts.providerKind.value === 'azure-speech';
    this.tts.regionField.hidden = !azure;
    this.tts.endpointField.hidden = azure;
  }

  private collectTtsInput(form: HTMLElement): ExternalTtsConfigInput {
    return {
      providerKind: this.tts.providerKind.value,
      endpoint: this.tts.endpoint.value,
      region: this.tts.region.value,
      model: this.tts.model.value,
      voice: this.tts.voice.value,
      keyStorage: form.querySelector<HTMLInputElement>('input[name="ttsKeyStorage"]:checked')?.value ?? null,
      enabled: this.tts.enabled.checked,
      consented: this.tts.consent.checked,
      apiKey: this.tts.apiKey.value,
    };
  }

  async submitTts(testConnection: boolean): Promise<void> {
    // TTS-R02c
    if (this.ttsBusy) {
      return;
    }
    this.ttsBusy = true;
    this.tts.save.disabled = true;
    this.tts.test.disabled = true;
    try {
      const form = this.root.querySelector('section') as HTMLElement;
      const inputData = this.collectTtsInput(form);
      const validation = validateExternalTtsInput(inputData);
      for (const key of Object.keys(this.tts.errors) as Array<keyof typeof this.tts.errors>) {
        this.tts.errors[key].textContent = validation.errors[key] ?? '';
      }
      this.tts.status.textContent = '';
      if (!validation.valid) {
        this.tts.status.textContent = 'Corrija os campos indicados.';
        return;
      }
      await saveExternalTtsConfig(this.api, inputData);
      // TTS-R03
      this.tts.apiKey.value = '';
      if (!testConnection) {
        this.tts.status.textContent = 'Configuração de voz salva.';
        return;
      }
      this.tts.status.textContent = 'Testando voz…';
      const response = await this.api.runtime.sendMessage({ type: ttsTestConnectionMessageType }) as TtsTestConnectionResult | undefined;
      // TTS-R06
      this.tts.status.textContent = response?.ok
        ? 'Voz neural externa confirmada.'
        : `Não foi possível confirmar a voz: ${response?.error ?? 'sem resposta do serviço em segundo plano'}`;
    } finally {
      this.ttsBusy = false;
      this.tts.save.disabled = false;
      this.tts.test.disabled = false;
    }
  }

  private async loadTts(): Promise<void> {
    const { config, hasKey } = await loadExternalTtsConfig(this.api);
    this.updateTtsVisibility();
    if (!config) {
      return;
    }
    this.tts.providerKind.value = config.providerKind;
    this.tts.endpoint.value = config.endpoint;
    this.tts.region.value = config.region;
    this.tts.model.value = config.model;
    this.tts.voice.value = config.voice;
    this.tts.enabled.checked = config.enabled;
    this.tts.consent.checked = config.consented;
    this.tts.apiKey.placeholder = hasKey ? 'Digite uma nova chave para substituir a atual' : 'Chave do serviço de voz (se exigida)';
    this.updateTtsVisibility();
  }

  private async load(): Promise<void> {
    const { config, hasKey } = await loadAiProviderConfig(this.api);
    if (!config) {
      return;
    }
    this.elements.provider.value = config.provider;
    this.elements.model.value = config.model;
    this.elements.endpoint.value = config.provider === 'custom' ? config.endpoint : '';
    this.elements.enabled.checked = config.enabled;
    this.elements.privacy.checked = config.privacyAcknowledged;
    const radio = this.elements.form.querySelector<HTMLInputElement>(`input[name="keyStorage"][value="${config.keyStorage}"]`);
    if (radio) {
      radio.checked = true;
    }
    this.elements.apiKey.placeholder = hasKey ? 'Digite uma nova chave para substituir a atual' : 'Digite a chave de API';
    this.updateProviderHelp();
  }
}

export function mountOptions(root: HTMLElement, api: BrowserApi): OptionsController {
  return new OptionsController(root, api);
}

const runningInTest = typeof process !== 'undefined' && process.env.VITEST === 'true';
if (!runningInTest) {
  const root = document.getElementById('app');
  const api = getBrowserApi();
  if (root && api) {
    mountOptions(root, api);
  }
}
