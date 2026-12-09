// Logique pure sur les liens (testable sans navigateur).

/** Lien web vers un autre site (http/https), à envoyer au navigateur par défaut. */
export function isExternal(href: string, origin: string): boolean {
  try {
    const u = new URL(href, origin)
    return (u.protocol === 'http:' || u.protocol === 'https:') && u.origin !== origin
  } catch {
    return false
  }
}
