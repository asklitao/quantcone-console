# QuantCone Frontend Customizations

QuantCone-specific frontend code lives **only** in this directory.
Anything outside `web/default/src/quantcone/` belongs to upstream new-api and
should be modified sparingly (and only when registered in `/CUSTOMIZE.md`).

## Layout

```
quantcone/
├── theme.css      # Tailwind v4 token overrides (brand colors)
├── pages/         # QuantCone-only routes (e.g. /marketplace)
├── components/    # QuantCone-branded shared components
├── i18n/          # zh-CN/zh-TW string overrides for re-branding
└── README.md      # this file
```

## Wire-in checklist (to do in step 3 of the plan)

1. `import './quantcone/theme.css'` in the root entry of `web/default`.
2. Replace `web/default/public/logo.png` and `favicon.ico` with QuantCone assets.
3. Register QuantCone-only pages on the TanStack Router using a dedicated
   `quantconeRoutes` tree to avoid editing the generated route tree manually.
