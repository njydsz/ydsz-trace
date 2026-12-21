/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      screens: {
        'xs': '480px',       // 大屏手机
        'sm': '640px',       // 平板竖屏（覆盖默认）
        'md': '768px',       // 平板横屏
        'lg': '1024px',      // 笔记本
        'xl': '1280px',      // 桌面
        '2xl': '1536px',     // 大桌面
      },
      colors: {
        brand: {
          50: '#fff2ee',
          100: '#ffe3da',
          200: '#ffc9b8',
          300: '#ffab93',
          400: '#f4836a',
          500: '#e8452c',
          600: '#c93a23',
          700: '#a82f1c',
          800: '#7c2315',
          900: '#52170e',
        },
      },
      spacing: {
        'safe-top': 'env(safe-area-inset-top)',
        'safe-bottom': 'env(safe-area-inset-bottom)',
        'safe-left': 'env(safe-area-inset-left)',
        'safe-right': 'env(safe-area-inset-right)',
      },
    },
  },
  plugins: [],
}
