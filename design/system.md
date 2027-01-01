# Sistema de diseño · Farmacia

Sistema visual de la app Farmacia sobre FluidUI. El tema `farmacia` extiende el skin `borealis`; la dirección light es `01-clasica-administrativa.html` y la dirección dark es `03-oscura-mostrador.html`. Todo lo que no tenga valor declarado en estas fuentes se considera heredado de Borealis; no se inventan medidas ni colores.

## Fuentes

- `themes/farmacia.theme.json` — tema FluidUI (`extends: "borealis"`), tokens semánticos y overrides `light` / `dark`.
- `design/farmacia-admin/01-clasica-administrativa.html` — paleta light, tipografía, espaciado, radios, sombras, componentes, modal y motion.
- `design/farmacia-admin/03-oscura-mostrador.html` — paleta dark, tipografía, espaciado, radios, foco, componentes y motion.
- `design/farmacia-admin/design.json` — título, brief y artboards de 1440 × 900 px.

## Colors

Tokens semánticos de `themes/farmacia.theme.json` (los valores light y dark están declarados en el tema; `radius` es el override `tokens.radius` y `ring` se resuelve desde `{primary}`).

| Token | Light | Dark | Fuente |
| --- | --- | --- | --- |
| `background` | `#f3f5f4` | `#0b1219` | `themes/farmacia.theme.json` |
| `foreground` | `#17201c` | `#e8f1f8` | `themes/farmacia.theme.json` |
| `card` | `#ffffff` | `#101a24` | `themes/farmacia.theme.json` |
| `cardForeground` | `#17201c` | `#e8f1f8` | `themes/farmacia.theme.json` |
| `popover` | `#ffffff` | `#142230` | `themes/farmacia.theme.json` |
| `popoverForeground` | `#17201c` | `#e8f1f8` | `themes/farmacia.theme.json` |
| `primary` | `#1f7a4d` | `#3ddc97` | `themes/farmacia.theme.json` |
| `primaryForeground` | `#ffffff` | `#04261a` | `themes/farmacia.theme.json` |
| `secondary` | `#f7f9f8` | `#142230` | `themes/farmacia.theme.json` |
| `secondaryForeground` | `#17201c` | `#e8f1f8` | `themes/farmacia.theme.json` |
| `muted` | `#f7f9f8` | `#0d161f` | `themes/farmacia.theme.json` |
| `mutedForeground` | `#56655e` | `#9db1c4` | `themes/farmacia.theme.json` |
| `accent` | `#e3f0e9` | `#12302a` | `themes/farmacia.theme.json` |
| `accentForeground` | `#16633e` | `#6ee7b7` | `themes/farmacia.theme.json` |
| `destructive` | `#b42318` | `#f87171` | `themes/farmacia.theme.json` |
| `destructiveForeground` | `#ffffff` | `#32191d` | `themes/farmacia.theme.json` |
| `border` | `#d8e0dc` | `#223344` | `themes/farmacia.theme.json` |
| `input` | `#b9c6c0` | `#5f7d97` | `themes/farmacia.theme.json` |
| `ring` | `#1f7a4d` | `#3ddc97` | `themes/farmacia.theme.json` (`{primary}`) |
| `sidebar` | `#1f2a26` | `#080f15` | `themes/farmacia.theme.json` |
| `sidebarForeground` | `#cfd8d3` | `#c7d6e4` | `themes/farmacia.theme.json` |
| `sidebarPrimary` | `#2f4039` | `#12302a` | `themes/farmacia.theme.json` |
| `sidebarPrimaryForeground` | `#ffffff` | `#eafff6` | `themes/farmacia.theme.json` |
| `sidebarAccent` | `#2a3833` | `#0f1b25` | `themes/farmacia.theme.json` |
| `sidebarAccentForeground` | `#ffffff` | `#eafff6` | `themes/farmacia.theme.json` |
| `sidebarBorder` | `#33443d` | `#182633` | `themes/farmacia.theme.json` |
| `sidebarRing` | `#9be3bd` | `#3ddc97` | `themes/farmacia.theme.json` |
| `radius` | `6px` | `6px` | `themes/farmacia.theme.json` (`tokens.radius`) |

Variables propias de los artboards que alimentan los componentes:

| Token | Light | Dark | Fuente |
| --- | --- | --- | --- |
| `--surface` | `#ffffff` | `#101a24` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--surface-alt` | `#f7f9f8` | `#0d161f` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--surface-raised` | `—` | `#142230` | `03-oscura-mostrador.html` |
| `--surface-header` | `—` | `#0f1b26` | `03-oscura-mostrador.html` |
| `--surface-hover` | `#f0f6f2` | `#15242f` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--surface-selected` | `#e3f0e9` | `#12302a` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--border-strong` | `#b9c6c0` | `#5f7d97` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--text` | `#17201c` | `#e8f1f8` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--text-muted` | `#56655e` | `#9db1c4` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--accent-strong` | `#16633e` | `#6ee7b7` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--accent-ink` | `#ffffff` | `#04261a` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--accent-soft` | `#e3f0e9` | `#12302a` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--danger` | `#b42318` | `#f87171` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--danger-strong` | `#8f1c13` | `#fca5a5` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--danger-soft` | `#fdecea` | `#32191d` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--danger-border` | `#e3a7a1` | `#7a323b` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--focus-ring` | `#1f7a4d` | `#3ddc97` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--focus-ring-sidebar` | `#9be3bd` | `#3ddc97` | `01-clasica-administrativa.html`; en `03` el foco de sidebar usa `--focus-ring` |
| `--focus-halo` | `rgba(31, 122, 77, 0.18)` | `rgba(61, 220, 151, 0.28)` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--sidebar-hover` | `#2a3833` | `#0f1b25` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--sidebar-active` | `#2f4039` | `#12302a` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--sidebar-muted` | `#9fb0a8` | `#90a5b8` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--sidebar-active-text` | `#ffffff` | `#eafff6` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |

## Typography

Familias y tamaños declarados en los artboards; el resto de la escala y los pesos no documentados se heredan de Borealis.

| Token / uso | Valor | Fuente |
| --- | --- | --- |
| `--font-ui` | `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `--font-mono` | `ui-monospace, SFMono-Regular, Menlo, monospace` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `body` | `13.5px` light · `13px` dark · `line-height: 1.45` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `h1 de página` | `23px / 700 / -0.015em` light · `21px / 700 / -0.01em` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `h2 de modal` | `18px / 700 / -0.01em` | `01-clasica-administrativa.html` |
| `field label` | `12px / 700` light · `12px / 600` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `table header` | `11px / 700 / uppercase / 0.045em` light · `10.5px / 700 / uppercase / 0.06em` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `modal field label` | `11px / 700 / uppercase / 0.04em` | `01-clasica-administrativa.html` |
| `helper / muted text` | `12px` light · `11.5px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `.cell-code` | `11.5px` mono light · `11px` mono dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `.stock-low` | `9.5px / 700 / uppercase / 0.03em` | `01-clasica-administrativa.html` |
| `escala restante` | `heredado de Borealis` | `themes/farmacia.theme.json` (`extends: borealis`) |

## Spacing

Valores de paddings y gaps presentes en el CSS de los artboards.

| Token / uso | Valor | Fuente |
| --- | --- | --- |
| `page gutter horizontal` | `28px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `page-header padding` | `18px 28px 14px` | `01-clasica-administrativa.html` |
| `list-view padding` | `18px 28px 26px` | `03-oscura-mostrador.html` |
| `toolbar padding` | `12px 28px` | `01-clasica-administrativa.html` |
| `layout gap` | `16px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `modal backdrop padding` | `24px` | `01-clasica-administrativa.html` |
| `modal head padding` | `18px 20px 12px` | `01-clasica-administrativa.html` |
| `modal body padding` | `16px 20px 4px` | `01-clasica-administrativa.html` |
| `modal foot padding` | `14px 20px 18px` | `01-clasica-administrativa.html` |
| `modal grid gap` | `12px 20px` | `01-clasica-administrativa.html` |
| `form grid gap` | `14px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `field stack gap` | `5px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `form actions gap` | `8px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `table cell padding` | `9px 10px` light · `7px 14px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `button padding / gap` | `8px 12px` / `6px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `row action padding / gap` | `5px 8px` / `6px` light · `4px 7px` / `2px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `nav link padding / gap` | `9px 10px` / `10px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `sidebar padding` | `14px 10px` light · `16px 10px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `modal close size` | `30px × 30px` | `01-clasica-administrativa.html` |
| `escala presente` | `2px · 4px · 6px · 8px · 10px · 12px · 14px · 16px · 18px · 20px · 24px · 28px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `escala restante` | `heredado de Borealis` | `themes/farmacia.theme.json` (`extends: borealis`) |

## Radius

El tema define `radius: 6` como base; los artboards usan variantes locales para controles, filas y contenedores.

| Token / uso | Valor | Fuente |
| --- | --- | --- |
| `radius` (tema) | `6px` | `themes/farmacia.theme.json` |
| `controles` | `6px` light (`btn`, inputs, `nav-link`) · `7px` dark (`btn`, inputs, `search-field input`) | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `row action` | `5px` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `brand-mark` | `7px` light · `8px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `modal` | `10px` | `01-clasica-administrativa.html` |
| `table-panel` | `10px` | `03-oscura-mostrador.html` |
| `form-panel` | `12px` | `03-oscura-mostrador.html` |
| `badge Bajo` | `4px` | `01-clasica-administrativa.html` |
| `nav-count` | `9px` | `01-clasica-administrativa.html` |
| `nav-tag` | `4px` light · `999px` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `count` | `999px` | `03-oscura-mostrador.html` |
| `view-toggle` | `7px` | `03-oscura-mostrador.html` |
| `pager-btn / modal-close` | `6px` | `01-clasica-administrativa.html` |
| `radios restantes` | `heredado de Borealis` | `themes/farmacia.theme.json` (`extends: borealis`) |

## Shadows

Sombras y halos de foco declarados en las fuentes.

| Token / uso | Valor | Fuente |
| --- | --- | --- |
| `--shadow-color` | `rgba(16, 32, 24, 0.12)` | `01-clasica-administrativa.html` |
| `.modal` | `0 18px 48px rgba(16, 24, 20, 0.24)` | `01-clasica-administrativa.html` |
| `.modal-backdrop` | `rgba(16, 24, 20, 0.45)` | `01-clasica-administrativa.html` |
| `focus-visible` light | `0 0 0 4px rgba(31, 122, 77, 0.18)` | `01-clasica-administrativa.html` (`--focus-halo`) |
| `--shadow-glow` | `rgba(61, 220, 151, 0.35)` | `03-oscura-mostrador.html` |
| `focus-visible` dark | `0 0 0 4px rgba(61, 220, 151, 0.28)` | `03-oscura-mostrador.html` (`--focus-halo`) |
| `.btn-row:focus-visible` dark | `0 0 0 4px rgba(61, 220, 151, 0.28), 0 0 12px rgba(61, 220, 151, 0.35)` | `03-oscura-mostrador.html` |
| `sombras restantes` | `heredado de Borealis` | `themes/farmacia.theme.json` (`extends: borealis`) |

## Motion

Transiciones observadas: `0.12s ease`; no hay `@keyframes` declarados en `01` ni en `03`.

| Token / uso | Valor | Fuente |
| --- | --- | --- |
| `.btn transition` | `background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `.btn-row transition` | `background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease` light · `background-color 0.12s ease, color 0.12s ease` dark | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `.field input / .search-field input transition` | `border-color 0.12s ease, box-shadow 0.12s ease` | `03-oscura-mostrador.html` |
| `.product-name transition` | `text-decoration-color 0.12s ease, color 0.12s ease` | `01-clasica-administrativa.html` |
| `.sidebar-toggle / .toggle-btn transition` | `background-color 0.12s ease, color 0.12s ease` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `prefers-reduced-motion: reduce` | `*, *::before, *::after { animation: none !important; transition: none !important; scroll-behavior: auto !important; }` | `01-clasica-administrativa.html`, `03-oscura-mostrador.html` |
| `animaciones / easing restantes` | `heredado de Borealis` | `themes/farmacia.theme.json` (`extends: borealis`) |

## Components

- **Botón primario (`.btn.btn-primary`)** — `01-clasica-administrativa.html`: fondo `--accent` (`#1f7a4d`), texto `--accent-ink` (`#ffffff`), hover `--accent-strong` (`#16633e`), `padding: 8px 12px`, `gap: 6px`, `radius: 6px`, `font-size: 13px / 600`, transición `0.12s ease`. En `03-oscura-mostrador.html`: fondo `#3ddc97`, texto `#04261a`, hover `#6ee7b7`, `radius: 7px`, `font-size: 12.5px / 600`.
- **Botón outline / secundario (`.btn-secondary`)** — `01-clasica-administrativa.html`: fondo `--surface` (`#ffffff`), borde `1px solid --border-strong` (`#b9c6c0`), texto `--text`, hover fondo `--surface-hover` (`#f0f6f2`). En `03-oscura-mostrador.html`: fondo `transparent`, borde `1px solid --border-strong` (`#5f7d97`), texto `--text`, hover `--surface-raised` (`#142230`).
- **Destructivo** — `01-clasica-administrativa.html` no declara `.btn-destructive`; el patrón destructivo es `.btn-row-delete`: fondo `--surface`, borde `--danger-border` (`#e3a7a1`), texto `--danger` (`#b42318`), hover borde `--danger`, fondo `--danger-soft` (`#fdecea`) y texto `--danger-strong` (`#8f1c13`). En `03-oscura-mostrador.html`: borde transparente y fondo transparente, texto `--danger` (`#f87171`), hover fondo `--danger-soft` (`#32191d`) y texto `--danger-strong` (`#fca5a5`). Los errores de campo reutilizan `--danger` y `--danger-soft`.
- **Input (`.field input`, `.search-field input`)** — `01-clasica-administrativa.html`: alto `34px` (búsqueda) o `36px` (formulario), borde `1px solid --border-strong` (`#b9c6c0`), `radius: 6px`, fondo `--surface`, texto `--text`, `font-size: 13px`, placeholder `--text-muted`; `:focus-visible` con `outline: 2px solid --focus-ring`, `outline-offset: 1px` y borde `--focus-ring`; error con borde `--danger` y fondo `--danger-soft`. En `03-oscura-mostrador.html`: `radius: 7px`, fondo `--surface-alt` (`#0d161f`), `font-size: 12.5px`, foco con `outline: 2px solid --focus-ring` más `box-shadow: 0 0 0 4px --focus-halo`; error con foco `--danger` y halo `--danger-border`.
- **Select (`.filter-select`)** — `01-clasica-administrativa.html`: alto `34px`, `padding: 0 8px`, borde `1px solid --border-strong`, `radius: 6px`, fondo `--surface`, texto `--text`, `font-size: 12.5px`, foco `outline: 2px solid --focus-ring` con offset `1px`. `03-oscura-mostrador.html` no declara una regla `.filter-select` propia.
- **Fila seleccionada (`.product-row.is-selected`)** — `01-clasica-administrativa.html`: fondo `--surface-selected` (`#e3f0e9`), primera celda con `border-left: 3px solid --accent` (`#1f7a4d`), hover conserva el fondo seleccionado y `.cell-code` pasa a `--text`. En `03-oscura-mostrador.html`: fondo `#12302a`, `border-left: 2px solid #3ddc97`, hover conserva la selección. La fila normal hace hover con `--surface-hover`.
- **Badge "Bajo" (`.stock-low`)** — `01-clasica-administrativa.html`: `padding: 1px 5px`, borde `1px solid --danger-border` (`#e3a7a1`), `radius: 4px`, fondo `--danger-soft` (`#fdecea`), texto `--danger-strong` (`#8f1c13`), `font-size: 9.5px / 700 / uppercase / letter-spacing 0.03em`. `03-oscura-mostrador.html` no declara `.stock-low`; para dark se usan los tokens danger equivalentes (`--danger-soft` `#32191d`, `--danger-strong` `#fca5a5`, `--danger-border` `#7a323b`).
- **Sidebar activo / hover (`.nav-link`)** — `01-clasica-administrativa.html`: sidebar `--sidebar` (`#1f2a26`) con borde `1px solid --sidebar-border` (`#33443d`); `.nav-link` `padding: 9px 10px`, `gap: 10px`, `radius: 6px`, texto `--sidebar-text` (`#cfd8d3`); hover fondo `--sidebar-hover` (`#2a3833`) y texto `--sidebar-active-text` (`#ffffff`); activo fondo `--sidebar-active` (`#2f4039`), texto `--sidebar-active-text` y `font-weight: 600`; ítems planeados en `--sidebar-muted` (`#9fb0a8`). En `03-oscura-mostrador.html`: sidebar `#080f15`, borde `#182633`, hover `#0f1b25` con texto `#eafff6`, activo con `border-left: 2px solid #3ddc97`, fondo `#12302a`, texto `#6ee7b7` y `font-weight: 600`.
- **Diálogo (`.modal`)** — `01-clasica-administrativa.html`: backdrop `rgba(16, 24, 20, 0.45)` con `padding: 24px`; modal `max-width: 560px`, borde `1px solid --border-strong`, `radius: 10px`, fondo `--surface`, sombra `0 18px 48px rgba(16, 24, 20, 0.24)`; cabecera `padding: 18px 20px 12px`, cuerpo `16px 20px 4px`, pie `14px 20px 18px` y `gap: 8px`; `.modal-close` de `30px × 30px` con `radius: 6px`. `03-oscura-mostrador.html` no declara reglas de modal propias.
- **Tabla y acciones de fila** — `01-clasica-administrativa.html`: celdas `padding: 9px 10px`, borde inferior `1px solid --border`, encabezado `11px / 700 / uppercase` con borde `--border-strong`; acciones `.btn-row` con `padding: 5px 8px`, `radius: 5px`, borde `1px solid --border` y hover `--border-strong` / `--surface-hover`. En `03-oscura-mostrador.html`: celdas `padding: 7px 14px`, encabezado sobre `--surface-header` (`#0f1b26`), acciones sin borde con texto `--text-muted`, hover `--surface-raised` y texto `--text`.
