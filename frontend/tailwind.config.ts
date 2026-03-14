import type { Config } from "tailwindcss";

export default {
  content: [
    "./components/**/*.{vue,ts}",
    "./layouts/**/*.vue",
    "./pages/**/*.vue",
    "./app.vue",
    "./app/**/*.{vue,ts}",
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: [
          "Atkinson Hyperlegible",
          "Segoe UI",
          "Roboto",
          "Helvetica",
          "Arial",
          "sans-serif",
        ],
        display: ["Crimson Pro", "Times New Roman", "serif"],
      },
      colors: {
        navy: {
          50: "#eef2f7",
          100: "#d5dce8",
          200: "#b0bdd1",
          300: "#8a9dba",
          400: "#6580a3",
          500: "#4a6789",
          600: "#3a5170",
          700: "#2d3f57",
          800: "#1e293b",
          900: "#111827",
          950: "#0a0f1a",
        },
        slate: {
          50: "#f8fafc",
          100: "#f1f5f9",
          200: "#e2e8f0",
          300: "#cbd5e1",
          400: "#94a3b8",
          500: "#64748b",
          600: "#475569",
          700: "#334155",
          800: "#1e293b",
          900: "#0f172a",
          950: "#020617",
        },
        accent: {
          primary: "#3b82f6",
          success: "#22c55e",
          warning: "#f59e0b",
          danger: "#ef4444",
        },
      },
    },
  },
  plugins: [],
} satisfies Config;
