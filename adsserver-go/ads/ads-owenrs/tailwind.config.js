/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        primary: "#004ac6",
        "primary-container": "#2563eb",
        secondary: "#565e74",
        "secondary-container": "#dae2fd",
        tertiary: "#006329",
        background: "#f8f9ff",
        surface: "#ffffff",
        "surface-container-low": "#eff4ff",
        "surface-container-high": "#dce9ff",
        "surface-container-lowest": "#ffffff",
        "on-surface": "#0b1c30",
        "on-surface-variant": "#434655",
        "on-secondary-container": "#5c647a",
        outline: "#737686",
        "outline-variant": "#c3c6d7",
        error: "#ba1a1a",
      },
      spacing: {
        "container-max": "1440px",
        "sidebar-width": "260px",
        "topbar-height": "64px",
      },
      fontFamily: {
        sans: ['Inter', 'sans-serif'],
        mono: ['JetBrains Mono', 'monospace'],
      },
    },
  },
  plugins: [],
}
