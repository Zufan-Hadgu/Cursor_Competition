/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./src/**/*.{js,jsx,ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        'eco-green': '#10b981',
        'eco-dark-green': '#059669',
        'eco-light-green': '#d1fae5',
      }
    },
  },
  plugins: [],
}

