// Which platform the site is showing. Shared by every page and remembered
// in this browser, so picking PC on the stats page sticks on trends too.
// PC and console are never mixed: every view filters by this.

export type Platform = 'console' | 'pc';
export const PLATFORMS: Platform[] = ['console', 'pc'];
export const PLATFORM_LABELS: Record<Platform, string> = { console: 'Console', pc: 'PC' };

const KEY = 'ow-platform';

// Starts as console so the prerendered HTML and the first render match;
// the saved pick is applied by loadSavedPlatform() once the page mounts.
export const platform = $state<{ value: Platform }>({ value: 'console' });

export function setPlatform(p: Platform) {
	platform.value = p;
	try {
		localStorage.setItem(KEY, p);
	} catch {
		// private mode / blocked storage: it just won't be remembered
	}
}

export function loadSavedPlatform() {
	try {
		if (localStorage.getItem(KEY) === 'pc') platform.value = 'pc';
	} catch {
		// ignore
	}
}

// Rows written before platforms existed have no platform field: console.
export const platformOf = (r: { platform?: string }): Platform =>
	r.platform === 'pc' ? 'pc' : 'console';
