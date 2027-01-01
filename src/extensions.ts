import { empty, type Server } from './api'

// Reviewed, declarative contributions. Never evaluate a template as code.
export interface Template {
  server: Server
  documentation: string
  description: [string, string]
}
export const templates: Template[] = [
  {
    server: {
      ...empty,
      key: 'openaiDeveloperDocs',
      name: 'OpenAI Docs',
      transport: 'http',
      url: 'https://developers.openai.com/mcp',
      origin: 'developers.openai.com',
      group: 'Docs',
      tags: ['docs'],
    },
    documentation: 'https://developers.openai.com/learn/docs-mcp',
    description: [
      '查询 OpenAI 开发文档。需要联网，无需 API Key。',
      'Search OpenAI developer documentation. Requires a network connection and no API key.',
    ],
  },
]
export interface LanguagePack {
  label: string
  messages: Record<string, string>
}
export const translations: Record<string, LanguagePack> = {}
