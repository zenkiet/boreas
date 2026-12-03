import { hits } from '#shared/server';

export const prerender = true;

export const GET = () => Response.json(hits);
