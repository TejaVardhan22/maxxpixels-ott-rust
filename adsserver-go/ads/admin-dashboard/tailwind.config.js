/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        admin: {
          50: '#f4f6f8',
          100: '#e3e8ee',
          200: '#c5d0dd',
          300: '#9cb1c5',
          400: '#6d8caa',
          500: '#4c6f90',
          600: '#3a5674',
          700: '#2f455d',
          800: '#1e2d3d',
          900: '#0f172a',
        }
      }
    },
  },
  plugins: [],
}
