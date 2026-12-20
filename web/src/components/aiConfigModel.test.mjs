import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import ts from 'typescript'

const source = readFileSync(new URL('./aiConfigModel.ts', import.meta.url), 'utf8')
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS },
})
const model = {}
new Function('require', 'exports', outputText)(createRequire(import.meta.url), model)
const { getAIModelFieldHint, readAIOptions } = model

test('仅官方 OpenAI 接口提示 Luna 默认值，且不覆盖显式模型', () => {
  for (const protocol of ['openai', 'responses']) {
    const options = readAIOptions(JSON.stringify({ protocol, model: 'my-model' }))
    for (const base of ['', 'https://api.openai.com/v1/', 'https://api.openai.com:443/v1', 'https://eu.api.openai.com/v1', 'https://jp.api.openai.com/v1']) {
      assert.match(getAIModelFieldHint(base, options, 'openai'), /gpt-6-luna/)
      assert.equal(options.model, 'my-model')
    }
  }
})

test('兼容网关、其他服务商和其他协议不提示 Luna 默认值', () => {
  const options = readAIOptions('')
  for (const base of ['https://gateway.example/v1', 'https://api.openai.com.example/v1', 'http://api.openai.com/v1']) {
    assert.doesNotMatch(getAIModelFieldHint(base, options, 'openai'), /gpt-6-luna/)
  }
  assert.doesNotMatch(getAIModelFieldHint('', options, 'deepseek'), /gpt-6-luna/)
  assert.doesNotMatch(getAIModelFieldHint('', readAIOptions('{"provider":"qwen"}'), 'openai'), /gpt-6-luna/)
  assert.doesNotMatch(getAIModelFieldHint('', readAIOptions('', 'ollama'), 'ollama'), /gpt-6-luna/)
})
