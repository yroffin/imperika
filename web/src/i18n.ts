import { MOST_CUBES, MOST_MARKS, MOST_THINGS } from './api/contract'
import type { AboutTechnology, Activity, Area, Cause, EventKind, KnownChange, KnownPlanet, KnownRecipe, KnownSystem, NumberName, Paint, Place, Planet, SearchedWorld, SeenCapsule, SeenCourse, SeenJump, SeenPerson, SeenPrinter, SeenProgress, SeenRefusal, SeenSpeed, SeenVigil, SeenVoyage, SeenWorks, ShipTime, Speed, Standing, System, Throttle, ThingKind, Told, Who } from './api/contract'

// Every text on screen lives here, in French, but for those of the file of the technologies: the server sends them (ADR 0036). Code stays in English.

const two = (value: number) => String(value).padStart(2, '0')
const decimal = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
const count = new Intl.NumberFormat('fr-FR')
const all = new Intl.ListFormat('fr-FR')
/** Ticks are real seconds (ADR 0004). */
const duration = (ticks: number) => {
  if (ticks < 60) return `${ticks} s`
  return ticks < 3600 ? `${Math.floor(ticks / 60)} min ${two(ticks % 60)}` : `${Math.floor(ticks / 3600)} h ${two(Math.floor(ticks / 60) % 60)}`
}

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
  ark_left: 'L’arche quitte une planète',
  ark_arrived: 'L’arche atteint une planète',
  course_chosen: 'Cap choisi : une planète',
  course_dropped: 'Cap abandonné : une planète',
  speed_set: 'Vitesse changée',
  jump_prepared: 'Saut préparé vers un système',
  jump_called_off: 'Saut annulé vers un système',
  jump_began: 'L’arche saute depuis une planète',
  jump_ended: 'L’arche arrive d’un saut près d’une planète',
  works_ordered: 'Travaux demandés',
  works_done: 'Les travaux sont finis',
  work_taken: 'Quelqu’un va travailler',
  recipe_set: 'Recette choisie',
  recipe_dropped: 'Recette retirée',
  printer_began: 'Une imprimante se met en route',
  printer_stopped: 'Une imprimante s’est arrêtée',
  carrying_taken: 'Quelqu’un va transporter',
  departure_asked: 'Départ demandé vers une planète',
  capsule_stopped: 'Une capsule est arrêtée',
  capsule_freed: 'Une capsule peut repartir',
  capsule_back: 'Une capsule revient d’une planète',
  search_asked: 'Fouille demandée sur une planète',
  software_found: 'Logiciel trouvé sur une planète',
  study_set: 'Une imprimante va étudier',
  study_dropped: 'Une imprimante n’étudie plus',
  goal_chosen: 'Objectif choisi',
  goal_dropped: 'Objectif abandonné',
  technology_studied: 'Technologie étudiée',
  technologies_changed: 'Nouveau fichier des technologies',
}
const causes: Record<Cause, string> = {
  time: 'c’était l’heure',
  presence: 'un joueur est là',
  absence: 'personne ne regarde',
  order: 'intervention',
  player: 'décision',
  hunger: 'la faim',
  fatigue: 'la fatigue',
  morale: 'le moral est bas',
  loneliness: 'la solitude',
  company: 'la compagnie',
  works: 'les travaux',
  printing: 'l’impression',
  lack: 'il manque quelque chose',
  full: 'la sortie est pleine',
  gathering: 'la récolte',
  recall: 'rappel avant la fin',
  study: 'l’étude',
  software: 'il manque un logiciel, à trouver sur un monde oublié',
  file: 'le serveur a démarré avec un autre fichier',
}
/** Without the seconds or the minutes when there are none: there is little room. */
const brief = (ticks: number) => duration(ticks).replace(/ 00$/, '')
/** A name of the file inside a sentence. */
const low = (name: string) => name.charAt(0).toLocaleLowerCase('fr') + name.slice(1)
/** One that the players may not know of has no name. */
const matter = (name: string | null) => name ?? 'Matière inconnue'
/** A cube of each. */
const each = (names: readonly (string | null)[]) => all.format(names.map((name) => `1 ${low(matter(name))}`))
/** What a technology may change, and how to tell its values. Those aboard are told as all the times are: in real ones (ADR 0004). */
const numbers: Record<NumberName, readonly [string, (value: number) => string]> = {
  wall_make_minutes: ['Construire une cellule de mur, de porte ou d’équipement', (value) => duration(value)],
  wall_away_minutes: ['Retirer une cellule de mur, de porte ou d’équipement', (value) => duration(value)],
  capsule_cubes: ['Cubes par trajet d’une capsule', (value) => count.format(value)],
  capsule_way_minutes: ['Aller d’une capsule, et autant au retour', (value) => duration(value)],
  recipe_speed_percent: ['Vitesse des recettes', (value) => `${count.format(value)} %`],
  jump_rest_hours: ['Repos des moteurs après un saut', (value) => duration(60 * value)],
}
const change = ({ number, before, after }: KnownChange) => {
  const [what, told] = numbers[number]
  return `${what} : ${told(after)}${before === after ? ', sans changement' : ` au lieu de ${told(before)}`}`
}
const standings: Record<Standing, string> = { known: 'Connue', studied: 'En cours d’étude', reach: 'À portée', later: 'Pas encore à portée' }
const trials = ({ made, left }: Pick<SeenProgress, 'made' | 'left'>) => `${made} / ${made + left} essais`
const activities: Record<Activity, string> = { stays: 'Reste sur place', walks: 'Marche', eats: 'Mange', sleeps: 'Dort', works: 'Travaille', carries: 'Transporte' }

/** Each place alone, then as a destination. */
const places: Record<Place, readonly [string, string]> = {
  void: ['Vide', 'le vide'],
  wall: ['Mur', 'le mur'],
  door: ['Porte', 'la porte'],
  corridor: ['Couloir', 'le couloir'],
  dormitory: ['Dortoir', 'le dortoir'],
  greenhouse: ['Serre', 'la serre'],
  infirmary: ['Infirmerie', 'l’infirmerie'],
  engines: ['Moteurs', 'les moteurs'],
  hull: ['Coque', 'la coque'],
  common: ['Salle commune', 'la salle commune'],
  brig: ['Prison', 'la prison'],
  thing: ['Équipement', 'l’équipement'],
}
const things: Record<ThingKind, string> = { reserve: 'Réserve', printer: 'Imprimante', capsule: 'Capsule' }
const speeds: Record<Speed, string> = { slow: 'Lente', cruise: 'Croisière', fast: 'Rapide', ultra: 'Ultra' }
const systems: Record<System, string> = { hd110067: 'HD 110067', hd136352: 'HD 136352' }
/** The planets have no name of ours: their star, then their letter. */
const planetName = (system: System, planet: Planet) => `${systems[system]} ${planet}`
const cells = (number: number) => `${count.format(number)} ${number > 1 ? 'cellules' : 'cellule'}`
const several = (number: number, one: string, more: string) => `${count.format(number)} ${number > 1 ? more : one}`
/** What an order changes: the cells to build, then the marks. */
const ordered = (built: number, added: number, rubbed: number) =>
  [built > 0 && cells(built), added > 0 && several(added, 'marque peinte', 'marques peintes'), rubbed > 0 && several(rubbed, 'marque effacée', 'marques effacées')].filter(Boolean).join(', ') || 'marques dans un autre ordre'
/** Rounded down: a room a little too small must not look large enough. */
const area = (squareMetres: number) => (squareMetres > 0 && squareMetres < 1 ? 'moins de 1 m²' : `${count.format(Math.floor(squareMetres))} m²`)
const worksLeft = ({ left, hands }: SeenWorks) => `${cells(left)}, ${count.format(hands)} au travail`
/** What someone does, with the name of their cube. Who has one, or goes for one, carries on the way too. */
const activity = ({ doing, thing }: Pick<SeenPerson, 'doing' | 'thing'>, load: string | null) => (load ? `${activities.carries} : ${low(load)}` : activities[thing ? 'carries' : doing])
const name = ({ name, robot }: Who) => name || `Robot ${robot}`

const throttles: Record<Throttle, string> = {
  free: '',
  same: '',
  bow_turns: 'L’arche tourne, réessayez dans',
  engines_rest: 'Les moteurs seront prêts dans',
  nears_arrival: 'Trop près de l’arrivée, attendez',
  jump: '',
}
const throttled = ({ throttle, wait }: SeenSpeed) => (throttles[throttle] ? `${throttles[throttle]} ${duration(wait)}.` : '')

export const t = {
  title: 'Imperika',
  version: (version: string) => (version === 'dev' ? version : `v${version}`),
  time: ({ day, hour, minute }: ShipTime) => `Jour ${count.format(day)}, ${two(hour)}:${two(minute)}`,
  vigil: ({ guards, lifted, left }: SeenVigil) => {
    if (lifted) return 'La Veille est levée'
    if (guards) return left === null ? 'La Veille protège l’arche' : `La Veille s’efface dans ${duration(left)}`
    return left === null ? 'L’arche est entre vos mains' : `La Veille revient dans ${duration(left)}`
  },
  voyage: (system: System, { planet, left }: SeenVoyage) => (left === null ? `Près de ${planetName(system, planet)}` : `Vers ${planetName(system, planet)}, arrivée dans ${duration(left)}`),
  next: (system: System, planet: Planet) => `Ensuite : ${planetName(system, planet)}`,
  planet: planetName,
  system: (system: System) => systems[system],
  sun: 'Le Soleil',
  /** The jump asked for or under way, nothing otherwise. */
  jump: ({ can, wait, to }: SeenJump) => {
    if (!to) return ''
    return can === 'jumping' ? `Saut vers ${systems[to]}, arrivée dans ${duration(wait)}` : `Saut vers ${systems[to]} dans ${duration(wait)}`
  },
  works: (works: SeenWorks) => `Travaux : ${worksLeft(works)}`,
  course: {
    title: 'Cap',
    open: 'Ouvrir le cap',
    close: 'Fermer',
    size: ({ size }: KnownPlanet) => `${decimal.format(size)} fois la Terre`,
    rank: ({ rank }: KnownPlanet) => (rank === 1 ? '1re depuis l’étoile' : `${rank}e depuis l’étoile`),
    here: 'L’arche est ici',
    towards: 'L’arche y va',
    chosen: 'Choisie',
    forgotten: (searched: boolean) => (searched ? 'Monde oublié, déjà fouillé' : 'Monde oublié, à fouiller'),
    read: 'Lire le message',
    hide: 'Replier le message',
    departs: ({ departs, next }: SeenCourse, voyage: SeenVoyage | null) =>
      departs === null ? 'Le cap et la vitesse attendent la fin du saut.'
        : `Départ${voyage?.left ? ', après la prochaine escale,' : ''} dans ${duration(departs)}${next ? '' : ', vers une planète tirée au sort'}.`,
    drop: 'Annuler le choix',
    leave: 'Partir maintenant',
    leaving: ({ leaving, wait }: SeenCourse) => ({
      ready: '',
      under_way: 'Partir maintenant : impossible pendant un voyage.',
      no_course: 'Partir maintenant : choisissez d’abord une planète.',
      too_soon: `Partir maintenant : possible dans ${duration(wait)}.`,
      jump: '',
      recalling: `L’arche partira dans ${duration(wait)}, quand les capsules seront revenues.`,
    })[leaving],
    /** Before one leaves: how long the capsules need. Nothing when none is away, or once it is asked for. */
    recall: ({ recall, leaving }: Pick<SeenCourse, 'recall' | 'leaving'>) => (recall > 0 && leaving === 'ready' ? `Partir maintenant rappelle les capsules : elles seront revenues dans ${duration(recall)}.` : ''),
    speed: 'Vitesse',
    speeds,
    lasts: (ticks: number) => `${ticks / 60} min`,
    /** Why the others cannot be chosen: once when it is the same for all, by speed otherwise. */
    throttled: ({ speeds: all }: SeenCourse) => {
      const others = all.filter(({ throttle }) => throttle !== 'same')
      const [first] = others
      if (first && others.every(({ throttle, wait }) => throttle === first.throttle && wait === first.wait)) return throttled(first)
      return others.filter(({ throttle }) => throttle !== 'free').map((seen) => `${speeds[seen.speed]} : ${throttled(seen)}`).join(' ')
    },
    look: 'Voir la planète',
    lookAtSun: 'Voir le Soleil',
    sunTooFaint: 'Le Soleil est trop pâle pour être vu d’ici.',
    jump: {
      title: 'Saut',
      there: ({ system, planets, lightYears }: KnownSystem) => `${systems[system]} : ${planets.length} planètes, à ${decimal.format(lightYears)} années-lumière du Soleil.`,
      here: ({ system, lightYears }: KnownSystem) => `Ici, ${systems[system]} : à ${decimal.format(lightYears)} années-lumière du Soleil.`,
      go: 'Sauter',
      confirm: 'Confirmer le saut',
      giveUp: 'Renoncer',
      callOff: 'Annuler le saut',
      recall: ({ recall }: Pick<SeenCourse, 'recall'>, { can }: Pick<SeenJump, 'can'>) => (recall > 0 && can === 'ready' ? `Sauter rappelle les capsules : elles seront revenues dans ${duration(recall)}.` : ''),
      why: ({ can, wait }: SeenJump) => ({
        ready: '',
        under_way: `Sauter : impossible pendant un voyage, arrivée dans ${duration(wait)}.`,
        engines_rest: `Sauter : les moteurs seront prêts dans ${duration(wait)}.`,
        preparing: '',
        jumping: '',
      })[can],
    },
    failed: 'L’ordre n’est pas parti. Réessayez.',
  },
  builder: {
    open: 'Aménager',
    title: 'Aménagement',
    close: 'Fermer',
    tools: 'Outils',
    /** What a tool paints. The last one clears: the bare floor is the corridor. */
    tool: (place: Place) => (place === 'corridor' ? 'Effacer' : places[place][0]),
    area: (place: Place, squareMetres: number) => (place === 'corridor' ? `${places.corridor[0]} : ${area(squareMetres)}` : area(squareMetres)),
    things: 'Équipements',
    thing: (kind: ThingKind) => things[kind],
    thingSize: '2 × 2 m',
    placed: (number: number, most: number) => `${several(number, 'équipement', 'équipements')} sur ${count.format(most)}`,
    paint: 'Peinture au sol',
    paints: { arrow: 'Flèche', line: 'Ligne', walkway: 'Passage piéton', landing: 'Atterrissage' } satisfies Record<Paint, string>,
    sizes: { arrow: '1 × 2 m', line: '1 m ou plus', walkway: '1 × 1 m ou plus', landing: '6 × 6 m' } satisfies Record<Paint, string>,
    marks: (marks: number, most: number) => `${several(marks, 'marque', 'marques')} sur ${count.format(most)}`,
    rub: 'Gommer',
    turn: 'Tourner (T)',
    /** Why the target may not be ordered. */
    refused: ({ why, room, least }: SeenRefusal, areas: readonly Area[]) => {
      if (why === 'no_door') return 'Une porte se pose sur 2 m de mur droit, ou dans une ouverture de 2 m au plus, avec du sol des deux côtés.'
      if (why === 'no_floor') return 'Une marque se peint sur du sol, pas sur un mur, la coque ou le vide.'
      if (why === 'too_many_marks') return `Il y a déjà ${MOST_MARKS} marques : gommez-en d’abord.`
      if (why === 'no_room') return 'Un équipement se pose sur 2 × 2 m de sol libre.'
      if (why === 'too_many_things') return `Il y a déjà ${MOST_THINGS} équipements : effacez-en d’abord.`
      if (why === 'no_access') return 'Il faut du sol devant les entrées et la sortie d’une imprimante, et à côté d’une réserve ou d’une capsule.'
      if (why === 'no_reserve') return 'Une imprimante ou une capsule a besoin d’une réserve à bord.'
      if (why === 'no_pad') return 'Une capsule se pose au milieu d’une zone d’atterrissage : peignez-la d’abord, et ne la gommez pas.'
      if (why === 'cubes_waiting') return 'Des cubes attendent une réserve : laissez les travaux en finir une d’abord.'
      if (why === 'cut_off' || !room) return 'On ne peut pas aller partout : il manque une porte ou un passage.'
      const has = areas.find(({ place }) => place === room)?.squareMetres ?? 0
      return `Trop petit : ${places[room][1]} ${room === 'engines' ? 'ont' : 'a'} ${area(has)}, il en faut ${count.format(Math.ceil(least))}.`
    },
    full: (most: number) => `${most} traits au plus : lancez les travaux, ou annulez-en.`,
    unchanged: 'Le brouillon ne change rien.',
    undo: 'Annuler le dernier trait',
    drop: 'Abandonner le brouillon',
    order: 'Lancer les travaux',
    failed: 'L’ordre n’est pas parti. Réessayez.',
    help: 'Glisser : dessiner. T : tourner la flèche ou l’imprimante. Bouton droit : tourner. Molette : zoom. Bouton du milieu, ou Espace et glisser : se déplacer. Échap ou B : fermer.',
  },
  name,
  material: matter,
  stock: {
    title: 'Stock',
    close: 'Fermer',
    material: 'Matière',
    // On two lines at the head of a column: the last word is alone on its own.
    kept: 'Dans\u00a0le stock',
    printers: 'Dans\u00a0les imprimantes',
    capsules: 'Dans\u00a0les capsules',
    robots: 'Sur\u00a0les robots',
    total: 'Total\u00a0à bord',
    cubes: (cubes: number) => count.format(cubes),
  },
  printer: {
    title: things.printer,
    close: 'Fermer',
    /** What it does, or why it waits, with the name of what it lacks. */
    state: ({ state, trial, left, held }: Pick<SeenPrinter, 'state' | 'trial' | 'left' | 'held'>, lacks: string | null) => ({
      works: `${trial ? 'Fait un essai' : 'Imprime'}, encore ${duration(left ?? 0)}${held ? ', puis se vide avant d’être démontée' : ''}`,
      none: 'Sans recette',
      leaving: 'Se vide avant d’être démontée',
      full: `Attend : ${causes.full}`,
      lacks: `Attend un cube : ${low(matter(lacks))}`,
      no_goal: 'Attend un objectif, à choisir dans les technologies',
      no_software: 'Attend un logiciel, à trouver sur un monde oublié',
      last_trials: 'Attend : les derniers essais se font sur d’autres imprimantes',
    })[state],
    recipe: 'Recette',
    none: 'Aucune',
    /** The recipes that nobody aboard knows: only how many. */
    toFind: (software: number) => (software > 0 ? `${several(software, 'logiciel reste', 'logiciels restent')} à trouver, sur des mondes oubliés.` : ''),
    /** A recipe, with the names of what it takes. */
    makes: ({ name, lasts }: Pick<KnownRecipe, 'name' | 'lasts'>, takes: readonly (string | null)[]) => `${name} : ${each(takes)}, ${duration(lasts)}`,
    study: 'Étude',
    /** The technology that the trials of a printer are for. */
    tries: (name: string, progress: Pick<SeenProgress, 'made' | 'left'>) => `${name} : ${trials(progress)}`,
    inputs: 'Entrées',
    output: 'Sortie',
    empty: 'Vide',
    cubes: (cubes: number) => `${cubes} / ${MOST_CUBES}`,
    failed: 'L’ordre n’est pas parti. Réessayez.',
  },
  /** What was found on a forgotten world. */
  found: {
    title: ({ system, planet }: Pick<SearchedWorld, 'system' | 'planet'>) => `Trouvé sur ${planetName(system, planet)}`,
    makes: ({ name, recipe }: Pick<AboutTechnology, 'name' | 'recipe'>) => `Un logiciel oublié : « ${name} ».${recipe ? ' Les imprimantes ont maintenant sa recette.' : ''}`,
    left: 'Ceux qui vivaient là ont laissé ces mots :',
    words: ({ words }: Pick<SearchedWorld, 'words'>) => `« ${words} »`,
    close: 'Fermer',
  },
  technologies: {
    title: 'Technologies',
    close: 'Fermer',
    /** What it is to be told of a software that nobody found. */
    unknown: 'Logiciel inconnu',
    toFind: 'À trouver sur un monde oublié',
    standing: (standing: Standing) => standings[standing],
    trials,
    isGoal: 'Objectif',
    /** What is wanted, what is studied for it, and why it waits. */
    noGoal: 'Aucun objectif : choisissez une technologie à étudier.',
    goal: (name: string) => `Objectif : ${low(name)}.`,
    studied: (name: string, progress: Pick<SeenProgress, 'made' | 'left'>) => `Étude en cours : ${low(name)}, ${trials(progress)}.`,
    missing: 'Il manque un logiciel, à trouver sur un monde oublié.',
    noPrinter: (chooses: boolean) => `Aucune imprimante n’étudie${chooses ? ' : cliquez sur une imprimante, puis choisissez « Étude »' : ''}.`,
    pick: 'Choisissez une technologie pour en savoir plus.',
    changes: 'Ce qu’elle change',
    change,
    recipe: 'Sa recette',
    needs: 'S’appuie sur',
    /** One that it builds on, and where the ark is with it: nothing for one still to be found. */
    need: (name: string, standing: Standing | undefined) => `${name} : ${(standing ? standings[standing] : 'à trouver sur un monde oublié').toLocaleLowerCase('fr')}`,
    trial: 'Un essai',
    takes: (takes: readonly (string | null)[], left: number) => `Il prend ${each(takes)}. Il en reste ${count.format(left)} à faire.`,
    aim: 'En faire l’objectif',
    drop: 'Abandonner l’objectif',
    failed: 'L’ordre n’est pas parti. Réessayez.',
    /** When one was just studied. */
    learned: (name: string) => `Technologie étudiée : ${low(name)}`,
    newRecipe: 'Les imprimantes ont maintenant sa recette.',
    /** The tree in place of the ship. */
    tree: {
      name: 'Arbre des technologies',
      back: 'Revenir à l’arche',
      flat: 'À plat',
      list: 'Liste',
      help: 'Glisser : tourner l’arbre. Molette : approcher. A et E : quart de tour. R : vue de départ. Clic ou flèches : choisir. F : à plat. G ou Échap : revenir à l’arche.',
      helpFlat: 'Glisser : se déplacer. Molette : approcher. R : vue de départ. Clic ou flèches : choisir. F : replier l’arbre. G ou Échap : revenir à l’arche.',
      /** What is between the materials of a recipe written in one line, and what comes after. */
      and: ' + ',
      gives: ' → ',
      lasts: (ticks: number) => ` · ${brief(ticks)}`,
      times: (trials: number) => ` × ${count.format(trials)}`,
    },
  },
  capsule: {
    title: things.capsule,
    close: 'Fermer',
    /** What it does, or why it stays. */
    state: ({ state, left, searching }: Pick<SeenCapsule, 'state' | 'left' | 'searching'>) => {
      const back = `retour dans ${duration(left ?? 0)}`
      return ({
        goes: searching ? `Part fouiller la planète, ${back}` : `Part vers la planète, ${back}`,
        loads: `Charge des cubes, ${back}`,
        searches: `Fouille la planète, ${back}`,
        comes_back: searching ? `Revient de sa fouille, ${back}` : `Revient, ${back}`,
        unloads: 'Les robots la vident',
        ready: 'Prête à partir',
        leaving: 'Va être démontée',
        stopped: 'Arrêtée',
        jump: 'Attend la fin du saut',
        under_way: 'Attend : l’arche est en voyage',
        too_late: 'Attend : elle ne serait pas revenue avant le départ de l’arche',
      })[state]
    },
    /** What comes after what it does, when it is to search, or not to go again. */
    then: ({ state, stopped, held, search, searching }: Pick<SeenCapsule, 'state' | 'stopped' | 'held' | 'search' | 'searching'>) => {
      if (search === 'asked' && !searching) return stopped ? 'Elle fouillera ce monde à son prochain trajet, puis restera ici.' : 'Elle fouillera ce monde à son prochain trajet.'
      if (held) return state === 'leaving' ? '' : 'Elle sera ensuite vidée et démontée.'
      return stopped && state !== 'stopped' ? 'Elle ne repartira pas ensuite.' : ''
    },
    brings: 'Chargement',
    empty: 'Vide',
    cubes: ({ cubes, hold }: Pick<SeenCapsule, 'cubes' | 'hold'>) => `${cubes} / ${hold}`,
    stop: 'Arrêter',
    free: 'Laisser repartir',
    search: 'Fouiller ce monde',
    /** Why it cannot be asked to search the forgotten world beside the ark. */
    cannot: ({ search }: Pick<SeenCapsule, 'search'>) => ({
      ready: '',
      none: '',
      searched: 'Ce monde oublié a déjà été fouillé.',
      leaving: '',
      asked: '',
      other: 'Une autre capsule fouille déjà ce monde.',
    })[search],
    failed: 'L’ordre n’est pas parti. Réessayez.',
  },
  crew: {
    doing: 'Activité',
    where: 'Où',
    since: 'Depuis',
    towards: 'Destination',
    /** Where they go: a thing for who carries, a room, or a work. Nothing when they only leave the way. */
    destination: ({ thing, room, site }: Pick<SeenPerson, 'thing' | 'room' | 'site'>) => (thing ? things[thing] : room ? places[room][0] : site ? 'Chantier' : ''),
    activity,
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
  /** Without the builder nor the letters of the panels where the main pointer is a finger. */
  help: (builds: boolean) => `Glisser : se déplacer. Bouton droit : tourner, et passer dessous. Molette : zoom. A et E : quart de tour. R : vue de départ. V : voir la planète. ${builds ? 'B : aménager. S : stock. G : technologies. ' : ''}Clic, vu du dessus : en savoir plus.`,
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
    voyage: 'Voyage',
    next: 'Ensuite',
    noNext: 'Au hasard',
    system: 'Système',
    between: 'Aucun : l’arche saute',
    jump: 'Saut',
    works: 'Travaux',
    worksLeft,
    noWorks: 'Aucun',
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
    choices: 'Montrer aussi qui choisit une pièce, va travailler ou va transporter',
    kind: (kind: EventKind) => events[kind],
    told: ({ kind, choice, who, planet, system, speed, cells: changed, added, rubbed, recipe, cubes, material, software, technology, file }: Pick<Told, 'kind' | 'choice' | 'who' | 'planet' | 'system' | 'speed' | 'cells'> & Partial<Pick<Told, 'added' | 'rubbed' | 'recipe' | 'cubes' | 'material' | 'software' | 'technology' | 'file'>>) => {
      const more = software ? ` : ${low(software)}` : kind === 'capsule_back' ? ` : ${several(cubes ?? 0, 'cube', 'cubes')}${material ? `, ${low(material)}` : ''}` : ''
      if (choice) return `${name(choice.who)} choisit ${places[choice.room][1]}`
      if (planet && system) return events[kind].replace('d’une planète', `de ${planetName(system, planet)}`).replace('une planète', planetName(system, planet)) + more
      if (system) return events[kind].replace('un système', systems[system])
      if (speed) return `${events[kind]} : ${speeds[speed].toLowerCase()}`
      if (recipe && kind !== 'printer_stopped') return `${events[kind]} : ${low(recipe)}`
      if (technology) return `${events[kind]} : ${kind === 'printer_began' || kind === 'printer_stopped' ? 'étude, ' : ''}${low(technology)}`
      if (file) return `${events[kind]} : ${file}`
      if (changed !== null) return `${events[kind]} : ${ordered(changed, added ?? 0, rubbed ?? 0)}`
      return who ? events[kind].replace('Quelqu’un', name(who)) : events[kind]
    },
    crew: 'À bord',
    who: 'Qui',
    cause: ({ why, by, material }: Pick<Told, 'why' | 'by'> & Partial<Pick<Told, 'material'>>) => {
      if (why === 'lack' && material) return `il manque un cube : ${low(material)}`
      return by ? `${causes[why]} de ${by}` : causes[why]
    },
  },
}
