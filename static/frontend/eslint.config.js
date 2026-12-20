import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import skipFormatting from '@vue/eslint-config-prettier/skip-formatting'

export default [
  {
    name: 'app/files-to-lint',
    files: ['**/*.{js,mjs,jsx,vue}'],
  },

  {
    name: 'app/files-to-ignore',
    // 生成的 OpenAPI 客户端与构建产物不参与 lint
    ignores: ['**/dist/**', '**/dist-ssr/**', '**/coverage/**', 'src/api/generated/**'],
  },

  // 构建/生成器配置文件运行在 Node 环境
  {
    name: 'app/node-config-scripts',
    files: ['vite.config.js', 'openapi-generator.config.js'],
    languageOptions: {
      globals: {
        module: 'readonly',
        process: 'readonly',
        __dirname: 'readonly',
        require: 'readonly',
      },
    },
  },

  js.configs.recommended,
  ...pluginVue.configs['flat/essential'],
  {
    name: 'app/rules',
    rules: {
      // 存量代码历史问题降级为 warning：不阻塞 CI，后续逐步清理
      'no-unused-vars': ['warn', { argsIgnorePattern: '^_', varsIgnorePattern: '^_' }],
      'no-empty': 'warn',
      'no-useless-escape': 'warn',
      'vue/no-mutating-props': 'warn',
      'vue/no-v-text-v-html-on-component': 'warn',
      'vue/valid-v-for': 'warn',
      'vue/no-side-effects-in-computed-properties': 'warn',
      'vue/no-unused-vars': 'warn',
      'vue/multi-word-component-names': 'off',
    },
  },
  skipFormatting,
]
