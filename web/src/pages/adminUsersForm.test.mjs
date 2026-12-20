import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import { URL } from 'node:url'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import ts from 'typescript'

const source = readFileSync(new URL('./AdminUsersForm.tsx', import.meta.url), 'utf8')
const { outputText } = ts.transpileModule(source, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, jsx: ts.JsxEmit.ReactJSX },
})
const component = {}
new Function('require', 'exports', outputText)(createRequire(import.meta.url), component)

test('账号数仅用于展示，20 人前后均可填写和提交新用户', () => {
  for (const count of [19, 20, 21]) {
    const html = renderToStaticMarkup(createElement(component.AdminUsersForm, {
      usersCount: count,
      username: '',
      password: '',
      onUsernameChange() {},
      onPasswordChange() {},
      onSubmit() {},
    }))
    assert.match(html, new RegExp(`已创建 ${count} 个用户`))
    assert.match(html, /<input[^>]*required/)
    assert.match(html, /<input[^>]*minLength="6"[^>]*type="password"/i)
    assert.match(html, /<button[^>]*type="submit"/)
    assert.doesNotMatch(html, /<(?:button|input)\b[^>]*\bdisabled\b/i)
  }
})
