import path from "node:path";
import { fileURLToPath, URL } from "node:url";
import { defineConfig, loadEnv, type ConfigEnv, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// Replaces the Go html/template variables in index.html during dev, where no Go server renders it.
function goTemplateDevPlugin(replacements: Record<string, string>): Plugin {
  return {
    name: "go-template-dev",
    transformIndexHtml: {
      order: "pre",
      handler(html) {
        for (const [key, value] of Object.entries(replacements)) {
          html = html.replace(new RegExp(`\\{\\{\\.${key}\\}\\}`, "g"), () => value);
        }

        return html;
      },
    },
    apply: "serve",
  };
}

const webRoot = fileURLToPath(new URL(".", import.meta.url));

const src = (dir: string) => fileURLToPath(new URL(`./src/${dir}`, import.meta.url));

// Gives the base URL a leading and a trailing slash, the form the Go server stores it in.
function normalizeBaseUrl(baseUrl: string | undefined): string {
  const path = (baseUrl ?? "").trim().replace(/^\/+|\/+$/g, "");

  return path === "" ? "/" : `/${path}/`;
}

// The defaults of the Go server, which the dev server can't ask for before it renders the page.
const devConfig = {
  version: "dev",
  maxSecretSize: 26 * 1024 * 1024,
  ttl: { min: 60, default: 24 * 3600, max: 7 * 24 * 3600 },
};

export default ({ command, mode }: ConfigEnv) => {
  process.env = { ...process.env, ...loadEnv(mode, process.cwd()) };

  // A build ignores this. For the dev server it stands in for http.baseUrl of the Go server it
  // proxies to.
  const devBaseUrl = normalizeBaseUrl(process.env.VITE_BASE_URL);

  // The Go server the dev server sends the API to. A second instance on the same machine sets
  // another one, in the shell or in .env.local.
  const proxyTarget = process.env.VITE_PROXY_TARGET || "http://127.0.0.1:7478";

  return defineConfig({
    // A build points at its own files with relative URLs only, so the one build runs under any
    // base URL. The Go server renders the base URL into index.html when it starts.
    base: command === "serve" ? devBaseUrl : "./",
    plugins: [
      goTemplateDevPlugin({
        BaseUrl: devBaseUrl,
        Config: JSON.stringify(devConfig),
      }),
      react(),
      tailwindcss(),
    ],
    resolve: {
      alias: [
        { find: "@app", replacement: src("") },
        { find: "@api", replacement: src("api") },
        { find: "@content", replacement: src("content") },
        { find: "@designs", replacement: src("designs") },
        { find: "@hooks", replacement: src("hooks") },
        { find: "@lib", replacement: src("lib") },
        { find: "@pages", replacement: src("pages") },
        { find: "@utils", replacement: src("utils") },
      ],
    },
    server: {
      proxy: {
        [`${devBaseUrl}api`]: {
          target: proxyTarget,
          secure: false,
        },
      },
    },
    build: {
      sourcemap: true,
      rollupOptions: {
        output: {
          // Locale chunks are named after their language and namespace, which the JSON file name
          // alone doesn't tell apart.
          chunkFileNames: (chunk) => {
            const locale = chunk.facadeModuleId?.match(/\/src\/i18n\/locales\/([^/]+)\/([^/]+)\.json$/);

            return locale ? `assets/locale-${locale[1]}-${locale[2]}-[hash].js` : "assets/[name]-[hash].js";
          },
          // The binary embeds the map. Without the source text it still resolves a trace to a
          // file, a line and a name, at a third of the size.
          sourcemapExcludeSources: true,
          // Paths from this folder, like src/main.tsx. From the map they point below assets/,
          // where the Go server answers 404 for the source text instead of the index page.
          sourcemapPathTransform: (source, mapPath) =>
            path.relative(webRoot, path.resolve(path.dirname(mapPath), source)).split(path.sep).join("/"),
        },
      },
    },
  });
};
