/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['"DM Sans"', 'system-ui', 'sans-serif'],
        mono: ['"JetBrains Mono"', 'ui-monospace', 'monospace'],
      },
      colors: {
        terminal: {
          bg: '#070b14',
          panel: '#0c1222',
          border: '#1e293b',
          muted: '#64748b',
        },
      },
      boxShadow: {
        glow: '0 0 60px -12px rgba(52, 211, 153, 0.15)',
      },
    },
  },
  plugins: [],
}
