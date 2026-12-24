import { defineConfig, loadEnv } from 'vite'
import type { ConfigEnv, Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'
import { fileURLToPath } from 'url'
import { readFileSync } from 'node:fs'
// import vueDevTools from 'vite-plugin-vue-devtools'
import viteCompression from 'vite-plugin-compression'
import Components from 'unplugin-vue-components/vite'
import AutoImport from 'unplugin-auto-import/vite'
import ElementPlus from 'unplugin-element-plus/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import tailwindcss from '@tailwindcss/vite'
// import { visualizer } from 'rollup-plugin-visualizer'

export default ({ mode, command }: ConfigEnv) => {
  const root = process.cwd()
  const env = loadEnv(mode, root)
  const { VITE_VERSION, VITE_PORT, VITE_BASE_URL, VITE_API_URL, VITE_API_PROXY_URL } = env
  const appVersion = VITE_VERSION?.trim()
  if (!appVersion) {
    throw new Error('VITE_VERSION must be set to the current release version')
  }
  const releaseNotes = getChangelogRelease(root, appVersion)
  const devUpdateVersion = command === 'serve' ? env.VITE_DEV_UPDATE_VERSION?.trim() : ''

  console.log(`🚀 API_URL = ${VITE_API_URL}`)
  console.log(`🚀 VERSION = ${VITE_VERSION}`)

  return defineConfig({
    define: {
      __APP_VERSION__: JSON.stringify(appVersion)
    },
    /** 须与线上部署子路径一致（如 `/app/`），否则 dist 内 JS/CSS 引用 404，异步路由下易出现「只壳子无内容」。 */
    base: VITE_BASE_URL,
    server: {
      port: Number(VITE_PORT),
      proxy: {
        // SSE 长连接单独配置：禁用超时、正确转发流式响应，避免 socket hang up
        '/api/sys_sse': {
          target: VITE_API_PROXY_URL,
          changeOrigin: true,
          timeout: 0,
          proxyTimeout: 0,
          configure: (proxy) => {
            proxy.on('proxyRes', (proxyRes, req, res) => {
              proxyRes.on('close', () => {
                if (proxyRes.errored && !res.closed) {
                  res.destroy(proxyRes.errored)
                }
              })
            })
          }
        },
        // 工作流执行过程通过 EventSource 推送，长任务期间保持代理连接。
        '/api/dev_process/run_stream': {
          target: VITE_API_PROXY_URL,
          changeOrigin: true,
          timeout: 0,
          proxyTimeout: 0,
          configure: (proxy) => {
            proxy.on('proxyRes', (proxyRes, req, res) => {
              proxyRes.on('close', () => {
                if (proxyRes.errored && !res.closed) {
                  res.destroy(proxyRes.errored)
                }
              })
            })
          }
        },
        // IM 聊天 WebSocket 升级，确保正确转发
        '/api/sys_im': {
          target: VITE_API_PROXY_URL,
          changeOrigin: true,
          ws: true
        },
        '/api': {
          target: VITE_API_PROXY_URL,
          changeOrigin: true,
          ws: true
        }
      },
      host: true
    },
    // 路径别名
    resolve: {
      /** 避免多份 vue / element-plus 并存导致运行时组件解析异常（表现为插槽里只有 <!---->） */
      dedupe: ['vue', 'element-plus'],
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
        '@views': resolvePath('src/views'),
        '@imgs': resolvePath('src/assets/images'),
        '@icons': resolvePath('src/assets/icons'),
        '@utils': resolvePath('src/utils'),
        '@stores': resolvePath('src/store'),
        '@styles': resolvePath('src/assets/styles')
      }
    },
    build: {
      target: 'es2015',
      outDir: 'dist',
      chunkSizeWarningLimit: 2000,
      minify: 'terser',
      terserOptions: {
        compress: {
          drop_console: true,
          drop_debugger: true
        }
      },
      dynamicImportVarsOptions: {
        warnOnError: true,
        exclude: [],
        include: ['src/views/**/*.vue']
      }
    },
    plugins: [
      releaseVersionPlugin(appVersion, releaseNotes, VITE_BASE_URL, devUpdateVersion),
      vue(),
      tailwindcss(),
      // 自动按需导入 API
      AutoImport({
        imports: ['vue', 'vue-router', 'pinia', '@vueuse/core'],
        dts: 'src/types/import/auto-imports.d.ts',
        resolvers: [ElementPlusResolver()],
        eslintrc: {
          enabled: true,
          filepath: './.auto-import.json',
          globalsPropValue: true
        }
      }),
      // 自动按需导入组件
      Components({
        dts: 'src/types/import/components.d.ts',
        resolvers: [ElementPlusResolver()]
      }),
      // 按需定制主题配置
      ElementPlus({
        useSource: true
      }),
      // 压缩
      viteCompression({
        verbose: false, // 是否在控制台输出压缩结果
        disable: false, // 是否禁用
        algorithm: 'gzip', // 压缩算法
        ext: '.gz', // 压缩后的文件名后缀
        threshold: 10240, // 只有大小大于该值的资源会被处理 10240B = 10KB
        deleteOriginFile: false // 压缩后是否删除原文件
      })
      //  调试VUE3组件，支持vue3.2+，vite2.9+，vite3.x+，vite4.x+，vite5.x+
      //  vueDevTools()
      // 打包分析
      // visualizer({
      //   open: true,
      //   gzipSize: true,
      //   brotliSize: true,
      //   filename: 'dist/stats.html' // 分析图生成的文件名及路径
      // }),
    ],
    // 依赖预构建：避免运行时重复请求与转换，提升首次加载速度
    optimizeDeps: {
      include: [
        'echarts/core',
        'echarts/charts',
        'echarts/components',
        'echarts/renderers',
        'xlsx',
        'xgplayer',
        'crypto-js',
        'file-saver',
        'vue-img-cutter',
        'element-plus/es',
        'element-plus/es/components/*/style/css',
        'element-plus/es/components/*/style/index'
      ]
    },
    css: {
      preprocessorOptions: {
        // sass variable and mixin
        scss: {
          additionalData: `
            @use "@styles/core/el-light.scss" as *; 
            @use "@styles/core/mixin.scss" as *;
          `
        }
      },
      postcss: {
        plugins: [
          {
            postcssPlugin: 'internal:charset-removal',
            AtRule: {
              charset: (atRule) => {
                if (atRule.name === 'charset') {
                  atRule.remove()
                }
              }
            }
          }
        ]
      }
    }
  })
}

interface ChangelogRelease {
  version: string
  title: string
  date: string
  changes: string[]
}

function getChangelogRelease(root: string, version: string): ChangelogRelease {
  const changelog = readFileSync(path.resolve(root, 'src/config/changelog.md'), 'utf8')
  const normalizedVersion = version.replace(/^v/, '')
  const release = changelog
    .split(/^##\s+/m)
    .slice(1)
    .map((section): ChangelogRelease | null => {
      const [heading = '', ...lines] = section.trim().split(/\r?\n/)
      const [label = '', date = ''] = heading.split(/\s+-\s+/)
      const match = label.match(/^v\d+\.\d+\.\d+\S*/)
      if (!match) return null

      return {
        version: match[0],
        title: label.slice(match[0].length).trim(),
        date: date.trim(),
        changes: lines.map((line) => line.match(/^\s*-\s+(.+)$/)?.[1]?.trim() ?? '').filter(Boolean)
      }
    })
    .find(
      (entry): entry is ChangelogRelease =>
        entry !== null && entry.version.replace(/^v/, '') === normalizedVersion
    )

  if (!release) {
    throw new Error(
      `src/config/changelog.md must include a release heading matching VITE_VERSION (${version})`
    )
  }
  return release
}

function releaseVersionPlugin(
  version: string,
  releaseNotes: ChangelogRelease,
  baseUrl: string,
  devUpdateVersion: string
): Plugin {
  const normalizedBase = baseUrl.endsWith('/') ? baseUrl : `${baseUrl}/`
  const devPaths = new Set(['/version.json', `${normalizedBase}version.json`])
  const manifest = JSON.stringify({ ...releaseNotes, version })
  const devManifest = devUpdateVersion
    ? JSON.stringify({ ...releaseNotes, version: devUpdateVersion })
    : manifest

  return {
    name: 'release-version-manifest',
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const pathname = new URL(req.url || '/', 'http://localhost').pathname
        if (!devPaths.has(pathname)) {
          next()
          return
        }

        res.statusCode = 200
        res.setHeader('Content-Type', 'application/json; charset=utf-8')
        res.setHeader('Cache-Control', 'no-store, no-cache, must-revalidate, proxy-revalidate')
        res.setHeader('Expires', '0')
        res.end(devManifest)
      })
    },
    generateBundle() {
      this.emitFile({
        type: 'asset',
        fileName: 'version.json',
        source: manifest
      })
    }
  }
}

function resolvePath(paths: string) {
  return path.resolve(__dirname, paths)
}
