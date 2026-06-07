/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        'brand-primary': '#1DB954', // Spotify green as inspiration
        'brand-dark': '#121212',
        'brand-surface': '#181818',
        'brand-elevated': '#282828',
        'brand-light': '#B3B3B3',
      },
      fontFamily: {
        sans: ['Inter', 'sans-serif'],
      }
    },
  },
  plugins: [],
};
