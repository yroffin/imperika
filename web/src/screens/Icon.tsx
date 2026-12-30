/** The icons, drawn in a square of 24, in the colour of the text and without fill. */
const PATHS = {
  builder: 'M3 21h18M5 21V10l7-5 7 5v11M9.5 21v-6h5v6',
  course: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM15.5 8.5l-2 5-5 2 2-5z',
  stock: 'M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9',
  technologies: 'M12 21v-7M12 14l-6-4M12 14l6-4M12 10V6M6 10a2.2 2.2 0 1 0 0-4.4A2.2 2.2 0 0 0 6 10zM18 10a2.2 2.2 0 1 0 0-4.4 2.2 2.2 0 0 0 0 4.4zM12 6a1.8 1.8 0 1 0 0-3.6A1.8 1.8 0 0 0 12 6z',
  menu: 'M4 6h16M4 12h16M4 18h16',
  vigil: 'M12 3l8 3v6c0 4.6-3.3 7.6-8 9-4.7-1.4-8-4.4-8-9V6z',
  humans: 'M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM2.5 20c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6M16 4.5a3.5 3.5 0 0 1 0 6.3M18 14.5c2.1.8 3.5 2.8 3.5 5.5',
  robots: 'M12 4v3M6 10a6 6 0 0 1 12 0v6a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2zM9.5 12h5M4 13v3M20 13v3',
  close: 'M6 6l12 12M18 6L6 18',
  left: 'M4 12a8 8 0 1 0 3-6.2M7 2v4h4',
  right: 'M20 12a8 8 0 1 1-3-6.2M17 2v4h-4',
  back: 'M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5',
  planet: 'M12 18a6 6 0 1 0 0-12 6 6 0 0 0 0 12zM3 15.5c3 1.6 15-3.5 18-7',
} as const
export type IconName = keyof typeof PATHS

/** What it means is always told by the words beside it, or by the name of its button. */
export function Icon({ of }: { of: IconName }) {
  return <svg className="icon" viewBox="0 0 24 24" aria-hidden="true"><path d={PATHS[of]} /></svg>
}
