// Runs before the page draws, so a saved theme never flashes the other one.
const theme = localStorage.getItem('theme')
if (theme) document.documentElement.dataset.theme = theme
