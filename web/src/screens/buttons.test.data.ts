// Reads the buttons of a page, for the tests. It is not a test, and the pages never import it.

/** Each button by its name, as a screen reader tells it, with whether it may be pressed. The parts of what is written on it are kept apart. */
export const buttonsOf = (html: string): (readonly [name: string, may: boolean])[] =>
  [...html.matchAll(/<button([^>]*)>(.*?)<\/button>/g)].map(([, how = '', inside = '']) => [/aria-label="([^"]*)"/.exec(how)?.[1] ?? inside.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|').replace(/^\||\|$/g, ''), !how.includes('disabled')])
