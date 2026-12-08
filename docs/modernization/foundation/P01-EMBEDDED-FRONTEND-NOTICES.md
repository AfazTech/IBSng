# P01 embedded frontend notices

Netrix builds a third-party notice asset from the installed, locked packages that contribute to the frontend. The Vite build collects the JavaScript chunk module paths, recognizes Vite's generated browser helper, and includes the Tailwind CSS source imported by `web/src/style.css`. For each identified package it reads the supplied license and notice files. A missing license stops the build. The generated document is embedded into `netrix` and served from `/third-party-notices.txt` on the local UI listener.

## Verified package inventory

| Component | Version | Bundled material and observed notice |
|---|---|---|
| `@vue/reactivity` | 3.5.47 | JavaScript chunk, MIT LICENSE |
| `@vue/runtime-core` | 3.5.47 | JavaScript chunk, MIT LICENSE |
| `@vue/runtime-dom` | 3.5.47 | JavaScript chunk, MIT LICENSE |
| `@vue/shared` | 3.5.47 | JavaScript chunk, MIT LICENSE |
| `tailwindcss` | 4.3.5 | Imported CSS, MIT LICENSE and banner |
| `vite` | 8.4.1 | Generated browser module-preload helper, MIT core terms in LICENSE.md. The entire supplied file is embedded, including its bundled dependency notices. |

The remaining Node toolchain dependency graph is build-time evidence. The qualification Go dependency scope is separate. Neither graph establishes compiled runtime inclusion. The original IBSng license and attribution remain in the repository. Go standard-library distribution notices and applicable source-distribution terms remain a separate packaging review item.

## Local test evidence

Isolated Linux amd64 tree from `0e6942c` with the notice implementation overlaid, Node 24.23.0 and Go 1.27.4. The locked install, typecheck/Vite build, gofmt, tagged package vet, 3/3 tagged embedded UI tests at 95.5% statement coverage, CGO-free build, and standalone smoke all exited zero. All six installed notice files match verbatim content in the generated report. Repeating the frontend build produced byte-identical notices and JS/CSS assets. Repeating the CGO-free binary build also produced an identical binary. Native CI remains to be confirmed on the published implementation commit.

| Build output | SHA-256 |
|---|---|
| `third-party-notices.txt` | `beaff45060d10c641186f4ed09b5cbd597c10c38a679b30b283bac4c617ce1fe` |
| `assets/index-DMwTcaDo.js` | `09055b0e18d41a90f577f811dc54b7d0038b43c4c50d4463e40c3187001ceb7a` |
| `assets/index-DzIObohG.css` | `105624ffdc695f66c2c3ab52821de10e72a6051ecbfc2e1428db45f5360b1d1b` |
