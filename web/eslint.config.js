import js from "@eslint/js"
import stylistic from "@stylistic/eslint-plugin"
import reactHooks from "eslint-plugin-react-hooks"
import reactRefresh from "eslint-plugin-react-refresh"
import { globalIgnores } from "eslint/config"
import globals from "globals"
import tseslint from "typescript-eslint"

export default tseslint.config([
  globalIgnores(["dist", "public"]),
  {
    files: ["**/*.{ts,tsx}"],
    extends: [
      js.configs.recommended,
      tseslint.configs.recommended,
      reactRefresh.configs.vite,
    ],
    languageOptions: {
      ecmaVersion: 2023,
      globals: globals.browser,
    },
    plugins: {
      "@stylistic": stylistic,
      "react-hooks": reactHooks,
    },
    rules: {
      "@stylistic/quotes": ["warn", "double"],
      "@stylistic/comma-dangle": [
        "warn",
        {
          arrays: "always-multiline",
          objects: "always-multiline",
          imports: "never",
          exports: "always-multiline",
          functions: "never",
        },
      ],
      "@stylistic/indent": ["error", 2, { "SwitchCase": 1 }],
      "@stylistic/multiline-ternary": "off",
      "@stylistic/no-trailing-spaces": ["warn"],
      "@stylistic/list-style": ["error", { overrides: { "{}": { singleLine: { spacing: "always" } } } }],
      "@typescript-eslint/no-unused-vars": ["warn"],
      "linebreak-style": ["error", "unix"],
      "react-refresh/only-export-components": ["warn", { allowConstantExport: true }],
      "react-hooks/rules-of-hooks": "error",
      "react-hooks/exhaustive-deps": "warn",
    },
  },
  {
    files: ["*.ts", "test/**/*.ts"],
    languageOptions: {
      globals: globals.node,
    },
  },
])
