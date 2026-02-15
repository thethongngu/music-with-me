let dark = $state(false);

export function isDark() { return dark; }

export function toggleTheme() {
	dark = !dark;
	applyTheme();
}

export function applyTheme() {
	if (typeof document !== 'undefined') {
		document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light');
	}
}
