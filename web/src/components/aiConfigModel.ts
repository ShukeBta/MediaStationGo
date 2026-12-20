export const AI_PROTOCOLS = [
  { value: 'openai', label: 'OpenAI Chat Completions（兼容 DeepSeek / Qwen）', base: 'https://api.openai.com/v1' },
  { value: 'responses', label: 'OpenAI Responses', base: 'https://api.openai.com/v1' },
  { value: 'anthropic', label: 'Anthropic Messages', base: 'https://api.anthropic.com/v1' },
  { value: 'gemini', label: 'Gemini GenerateContent', base: 'https://generativelanguage.googleapis.com/v1beta' },
  { value: 'ollama', label: 'Ollama 本地接口', base: 'http://localhost:11434' },
]

export function isAIProvider(provider: string): boolean {
  return ['openai', 'deepseek', 'qwen', 'anthropic', 'gemini', 'ollama'].includes(provider)
}

export function readAIOptions(extra: string | undefined, provider = 'openai'): Record<string, unknown> & { protocol: string; model: string } {
  let options: Record<string, unknown> = {}
  try {
    const parsed: unknown = JSON.parse(extra || '{}')
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) options = parsed as Record<string, unknown>
  } catch { /* Older configurations may not have AI options. */ }
  const source = typeof options.provider === 'string' ? options.provider : provider
  const fallback = ['anthropic', 'gemini', 'ollama'].includes(source) ? source : 'openai'
  return {
    ...options,
    protocol: typeof options.protocol === 'string' ? options.protocol : fallback,
    model: typeof options.model === 'string' ? options.model : '',
  }
}

export function aiUsesKeylessLocalService(provider: string, extra: string | undefined): boolean {
  return isAIProvider(provider) && readAIOptions(extra, provider).protocol === 'ollama'
}

export function getAIModelFieldHint(
  baseURL: string,
  options: { protocol: string; provider?: unknown },
  provider: string,
): string {
  if (options.protocol !== 'openai' && options.protocol !== 'responses') {
    return '填写服务商提供或本地已安装的模型 ID'
  }
  const effectiveProvider = String(options.provider || provider).trim().toLowerCase()
  if (effectiveProvider === 'openai' && usesOfficialOpenAIEndpoint(baseURL)) {
    return '可留空使用服务端配置；官方默认 gpt-6-luna'
  }
  return '建议填写当前服务端点支持的模型 ID'
}

// Keep this hint aligned with the backend's supported Luna default endpoints.
const OPENAI_LUNA_HOSTS = new Set([
  'api.openai.com',
  'us.api.openai.com', 'eu.api.openai.com', 'au.api.openai.com',
  'in.api.openai.com', 'jp.api.openai.com',
])

function usesOfficialOpenAIEndpoint(baseURL: string): boolean {
  const endpoint = baseURL.trim()
  if (!endpoint) return true
  try {
    const url = new URL(endpoint)
    return url.protocol === 'https:' && OPENAI_LUNA_HOSTS.has(url.hostname) &&
      !url.port && !url.username && !url.password
  } catch {
    return false
  }
}
