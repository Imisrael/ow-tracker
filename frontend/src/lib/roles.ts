export type Role = 'tank' | 'damage' | 'support';
export type RoleFilter = 'all' | Role;

export const ROLE_LABELS: Record<RoleFilter, string> = {
	all: 'All',
	tank: 'Tank',
	damage: 'DPS',
	support: 'Support'
};

const tank = [
    'dmon',
	'dva',
	'doomfist',
	'domina',
	'hazard',
	'junker-queen',
	'mauga',
	'orisa',
	'ramattra',
	'reinhardt',
	'roadhog',
	'sigma',
	'winston',
	'wrecking-ball',
	'zarya'
];

const damage = [
    'anran',
	'ashe',
	'bastion',
	'cassidy',
	'echo',
    'emre',
	'freja',
	'genji',
	'hanzo',
	'hudson',
	'junkrat',
	'mei',
	'pharah',
	'reaper',
    'shion',
	'sojourn',
	'soldier-76',
	'symmetra',
	'torbjorn',
	'tracer',
	'venture',
	'widowmaker'
];

const support = [
	'ana',
	'baptiste',
	'brigitte',
	'doctrine',
	'illari',
    'jetpack-cat',
	'juno',
	'kiriko',
	'lifeweaver',
	'lucio',
	'mercy',
	'mizuki',
    'moira',
	'sombra',
	'wuyang',
	'zenyatta'
];

export const HERO_ROLES: Record<string, Role> = Object.fromEntries([
	...tank.map((h) => [h, 'tank'] as const),
	...damage.map((h) => [h, 'damage'] as const),
	...support.map((h) => [h, 'support'] as const)
]);

export function roleOf(hero: string): Role | undefined {
	return HERO_ROLES[hero];
}
