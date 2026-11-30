export function pairingPagePath(token: string): string {
  return `/parear?token=${encodeURIComponent(token)}`;
}

/** O `next` precisa carregar o token. Um query solto ao lado de `next` se perde no login. */
export function pairingLoginPath(token: string): string {
  return `/entrar?next=${encodeURIComponent(pairingPagePath(token))}`;
}
