import type { Activity, Cause, EventKind, Place, SeenVigil, ShipTime, Told, Who } from './api/contract'

// Every text on screen lives here, in French. Code stays in English.

const two = (value: number) => String(value).padStart(2, '0')
const count = new Intl.NumberFormat('fr-FR')
/** Ticks are real seconds (ADR 0004). */
const duration = (ticks: number) => (ticks < 60 ? `${ticks} s` : `${Math.floor(ticks / 60)} min ${two(ticks % 60)}`)

const events: Record<EventKind, string> = {
  world_born: 'Le monde s’éveille',
  day_began: 'Un nouveau jour commence',
  player_arrived: 'Un joueur regarde',
  player_left: 'Plus aucun joueur ne regarde',
  vigil_went: 'La Veille s’est effacée',
  vigil_came: 'La Veille protège l’arche',
  vigil_lifted: 'La Veille est levée',
  vigil_restored: 'La Veille est rétablie',
  room_chosen: 'Une pièce est choisie',
  morale_low: 'Quelqu’un perd le moral',
  morale_back: 'Quelqu’un reprend le moral',
}
const causes: Record<Cause, string> = {
  time: 'c’était l’heure',
  presence: 'un joueur est là',
  absence: 'personne ne regarde',
  order: 'intervention',
  hunger: 'la faim',
  fatigue: 'la fatigue',
  morale: 'le moral est bas',
  loneliness: 'la solitude',
  company: 'la compagnie',
}
const activities: Record<Activity, string> = { stays: 'Reste sur place', walks: 'Marche', eats: 'Mange', sleeps: 'Dort' }

/** Each place alone, then as a destination. */
const places: Record<Place, readonly [string, string]> = {
  void: ['Vide', 'le vide'],
  wall: ['Mur', 'le mur'],
  door: ['Porte', 'la porte'],
  corridor: ['Couloir', 'le couloir'],
  dormitory: ['Dortoir', 'le dortoir'],
  greenhouse: ['Serre', 'la serre'],
  infirmary: ['Infirmerie', 'l’infirmerie'],
  engines: ['Machines', 'les machines'],
}
const name = ({ name, robot }: Who) => name || `Robot ${robot}`

export const t = {
  title: 'Imperika',
  version: (version: string) => (version === 'dev' ? version : `v${version}`),
  time: ({ day, hour, minute }: ShipTime) => `Jour ${count.format(day)}, ${two(hour)}:${two(minute)}`,
  vigil: ({ guards, lifted, left }: SeenVigil) => {
    if (lifted) return 'La Veille est levée'
    if (guards) return left === null ? 'La Veille protège l’arche' : `La Veille s’efface dans ${duration(left)}`
    return left === null ? 'L’arche est entre vos mains' : `La Veille revient dans ${duration(left)}`
  },
  name,
  crew: {
    doing: 'Activité',
    where: 'Où',
    since: 'Depuis',
    towards: 'Destination',
    activity: (doing: Activity) => activities[doing],
    hunger: 'Faim',
    fatigue: 'Fatigue',
    morale: 'Moral',
    points: (points: number) => `${points} / 100`,
    kind: ({ name }: Who) => (name ? 'Humain' : 'Robot'),
    portrait: (who: Who) => `Portrait : ${name(who)}. Flèches gauche et droite pour tourner.`,
    turn: 'Glisser pour tourner',
    place: (place: Place) => places[place][0],
  },
  connecting: 'Connexion à l’arche…',
  lost: 'Liaison perdue. Nouvel essai…',
  crewLate: 'L’équipage n’a pas pu s’afficher. Nouvel essai…',
  help: 'Glisser : se déplacer. Bouton droit : tourner et incliner. Molette : zoom. A et E : quart de tour. R : vue de départ. Clic : voir qui c’est.',
  noWebGL: 'Votre navigateur ne peut pas afficher la 3D. Activez l’accélération matérielle, puis rechargez la page.',
  toAdmin: 'Observer',
  toGame: 'Jouer',
  signOut: 'Se déconnecter',
  signIn: {
    provider: 'Se connecter',
    password: 'Mot de passe de la démo',
    demo: 'Entrer',
    failed: 'La connexion a échoué. Réessayez.',
    refused: 'Ce compte n’a pas accès à l’arche.',
    wrongPassword: 'Ce mot de passe n’est pas le bon. Il est affiché au démarrage du serveur.',
    offline: 'Le serveur ne répond pas. Réessayez dans un instant.',
  },
  admin: {
    title: 'Observation',
    unseen: 'Votre regard ne compte pas : le monde continue comme si personne n’était là.',
    now: 'Maintenant',
    clock: 'Heure du bord',
    tick: 'Pas de calcul',
    tickValue: (tick: number) => count.format(tick),
    players: 'Joueurs',
    watched: (watched: boolean) => (watched ? 'Quelqu’un regarde' : 'Personne ne regarde'),
    vigil: 'Veille',
    act: 'Intervenir',
    lift: 'Lever la Veille',
    liftHelp: 'L’arche devient vulnérable, même sans joueur, jusqu’à ce que vous la rétablissiez.',
    restore: 'Rétablir la Veille',
    restoreHelp: 'Elle protège aussitôt l’arche si aucun joueur ne regarde.',
    actFailed: 'L’intervention n’est pas passée. Réessayez.',
    sandbox: 'Bac à sable',
    sandboxHelp: 'Fait vivre une copie du monde en accéléré, sans toucher au vrai.',
    days: 'Jours à simuler',
    run: 'Simuler',
    running: 'Simulation…',
    forecastFailed: 'La simulation a échoué, ou une autre est en cours.',
    forecast: (days: number, ms: number) => `${count.format(days)} jours vécus en ${count.format(ms)} ms`,
    times: (events: number) => `${count.format(events)} fois`,
    journal: 'Journal',
    when: 'Quand',
    what: 'Quoi',
    why: 'Pourquoi',
    older: 'Voir plus ancien',
    journalFailed: 'Le journal n’a pas pu être lu.',
    choices: 'Montrer aussi les choix de pièce',
    kind: (kind: EventKind) => events[kind],
    told: ({ kind, choice, who }: Pick<Told, 'kind' | 'choice' | 'who'>) => {
      if (choice) return `${name(choice.who)} choisit ${places[choice.room][1]}`
      return who ? events[kind].replace('Quelqu’un', name(who)) : events[kind]
    },
    crew: 'À bord',
    who: 'Qui',
    cause: ({ why, by }: Pick<Told, 'why' | 'by'>) => (by ? `${causes[why]} de ${by}` : causes[why]),
  },
}
