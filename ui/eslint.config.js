import js from '@eslint/js';
import pluginVue from 'eslint-plugin-vue';
import globals from 'globals';
import prettier from 'eslint-config-prettier';

export default [
  {
    ignores: ['node_modules/**', 'dist/**', '../dist/**'],
  },
  js.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  {
    files: ['**/*.{js,vue}'],
    languageOptions: {
      ecmaVersion: 'latest',
      sourceType: 'module',
      globals: globals.browser,
    },
  },
  {
    // vite.config.js runs in Node, not the browser
    files: ['vite.config.js'],
    languageOptions: {
      globals: globals.node,
    },
  },
  // Turns off ESLint rules that conflict with Prettier. Keep this last.
  prettier,
];
