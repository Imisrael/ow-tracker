import data from '$lib/data/latest.json';
import {readFileSync} from "node:fs";


export const prerender = true

export function load() {
    const bastahds = {'stats': data}
    return bastahds;
}
