import { readdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join } from 'node:path'
import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

function frontendNotices(): Plugin {
  const require = createRequire(import.meta.url)
  return {
    name: 'netrix-frontend-notices',
    generateBundle(_options, bundle) {
      // style.css imports Tailwind's CSS even though it has no JS chunk module.
      const directories = new Set([dirname(require.resolve('tailwindcss/package.json'))])
      for (const artifact of Object.values(bundle)) {
        if (artifact.type !== 'chunk') continue
        for (const id of Object.keys(artifact.modules)) {
          if (id.startsWith('\0vite/')) {
            directories.add(dirname(require.resolve('vite/package.json')))
            continue
          }
          const path = id.replaceAll('\\', '/').split('?', 1)[0]
          const marker = '/node_modules/'
          const start = path.lastIndexOf(marker)
          if (start === -1) continue
          const root = start + marker.length
          const parts = path.slice(root).split('/')
          const name = parts[0].startsWith('@') ? parts.slice(0, 2).join('/') : parts[0]
          directories.add(path.slice(0, root) + name)
        }
      }

      const notices = [...directories].map((directory) => {
        const { name, version, license } = JSON.parse(readFileSync(join(directory, 'package.json'), 'utf8'))
        const files = readdirSync(directory).filter((file) => /^(LICENSE|NOTICE)(\.[a-z]+)?$/i.test(file)).sort()
        if (!files.some((file) => /^LICENSE/i.test(file))) {
          this.error(`Missing bundled license file for ${name} ${version}`)
        }
        const texts = files.map((file) => readFileSync(join(directory, file), 'utf8'))
        return `${name} ${version} (${license})\n${texts.join('\n\n')}`
      }).sort()
      this.emitFile({
        type: 'asset',
        fileName: 'third-party-notices.txt',
        source: `Netrix frontend third-party notices\n\n${notices.join('\n\n')}`,
      })
    },
  }
}

export default defineConfig({
  plugins: [vue(), tailwindcss(), frontendNotices()],
  build: {
    outDir: '../internal/webui/dist',
    emptyOutDir: true,
    sourcemap: false,
  },
})
