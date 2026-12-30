import { expect, it } from 'vitest'
import type { NumberName, SeenCapsule, SeenCourse, SeenJump, SeenRefusal, SeenSpeed } from './api/contract'
import { t } from './i18n'
import { ENTRIES, VIEWS } from './screens/entries'

it('tells the time aboard', () => {
  expect(t.time({ day: 3, hour: 7, minute: 5 })).toBe('Jour 3, 07:05')
})
it('tells who holds the ark', () => {
  const vigil = { guards: true, lifted: false, left: null, strength: 1 }
  expect(t.vigil(vigil)).toBe('La Veille protège l’arche')
  expect(t.vigil({ ...vigil, left: 42 })).toBe('La Veille s’efface dans 42 s')
  expect(t.vigil({ ...vigil, guards: false })).toBe('L’arche est entre vos mains')
  expect(t.vigil({ ...vigil, guards: false, left: 245 })).toBe('La Veille revient dans 4 min 05')
  expect(t.vigil({ ...vigil, guards: false, lifted: true })).toBe('La Veille est levée')
})
it('signs the interventions', () => {
  expect(t.admin.cause({ why: 'order', by: 'a@example.com' })).toBe('intervention de a@example.com')
  expect(t.admin.cause({ why: 'time', by: '' })).toBe('c’était l’heure')
})
it('tells the keys as they are', () => {
  expect(t.menu.pointers).toContainEqual(['Bouton droit', 'tourner, et passer dessous'])
  expect(t.menu.pointers).toContainEqual(['Clic, vu du dessus', 'en savoir plus'])
  expect([...ENTRIES, ...VIEWS].map(({ key, name }) => `${key} ${name}`)).toEqual(['b Construire', 'c Cap', 's Stock', 'g Technologies', 'a Tourner à gauche', 'e Tourner à droite', 'r Vue de départ', 'v Voir la planète'])
  expect(t.builder.help).toContain('Espace et glisser : se déplacer. Échap ou B : fermer.')
})
it('tells who goes where', () => {
  const choice = { who: { name: '', robot: 7 }, room: 'greenhouse' } as const
  expect(t.admin.told({ kind: 'room_chosen', choice, who: null, planet: null, system: null, speed: null, cells: null })).toBe('Robot 7 choisit la serre')
  expect(t.admin.told({ kind: 'day_began', choice: null, who: null, planet: null, system: null, speed: null, cells: null })).toBe('Un nouveau jour commence')
  expect(t.admin.told({ kind: 'morale_low', choice: null, who: { name: 'Anouk', robot: 0 }, planet: null, system: null, speed: null, cells: null })).toBe('Anouk perd le moral')
  expect(t.admin.told({ kind: 'morale_back', choice: null, who: { name: 'Anouk', robot: 0 }, planet: null, system: null, speed: null, cells: null })).toBe('Anouk reprend le moral')
  expect(t.name({ name: 'Anouk', robot: 0 })).toBe('Anouk')
  expect((['stays', 'walks', 'eats', 'sleeps', 'works'] as const).map((doing) => t.crew.activity({ doing, thing: null }, null))).toEqual(['Reste sur place', 'Marche', 'Mange', 'Dort', 'Travaille'])
  expect(t.crew.points(62)).toBe('62')
  const since = { day: 8, hour: 5, minute: 3 }
  expect([t.crew.who({ name: 'Anouk', robot: 0 }, since), t.crew.who({ name: '', robot: 3 }, since)]).toEqual(['Humain, depuis le jour 8, 05:03', 'Robot, depuis le jour 8, 05:03'])
  expect(t.crew.place('corridor')).toBe('Couloir')
})
it('tells where the ark is, and where it goes', () => {
  expect(t.voyage('HD 110067 b', { left: null })).toBe('En orbite : HD 110067 b')
  expect(t.voyage('HD 110067 c', { left: 2832 })).toBe('Vers HD 110067 c, arrivée dans 47 min 12')
  expect(t.admin.told({ kind: 'ark_left', choice: null, who: null, planet: 'HD 110067 b', system: 'HD 110067', speed: null, cells: null })).toBe('L’arche quitte HD 110067 b')
  expect(t.admin.told({ kind: 'ark_arrived', choice: null, who: null, planet: 'HD 110067 g', system: 'HD 110067', speed: null, cells: null })).toBe('L’arche atteint HD 110067 g')
  expect(t.voyage('HD 136352 b', { left: null })).toBe('En orbite : HD 136352 b')
  expect(t.next('HD 136352 d')).toBe('Ensuite : HD 136352 d')
  expect(t.admin.told({ kind: 'ark_left', choice: null, who: null, planet: 'HD 136352 b', system: 'HD 136352', speed: null, cells: null })).toBe('L’arche quitte HD 136352 b')
  expect(t.admin.kind('ark_left')).toBe('L’arche quitte une planète')
  // A name of the file is told as it is written there.
  expect(t.admin.told({ kind: 'ark_left', choice: null, who: null, planet: '$& Prime', system: 'x', speed: null, cells: null })).toBe('L’arche quitte $& Prime')
})
it('tells the course', () => {
  const course = { stop: 0, next: null, open: [], held: false, departs: 7200, recall: 0, leaving: 'no_course', wait: 0, speed: 'cruise', speeds: [] } as const
  const beside = { planet: 'b', left: null } as const
  expect(t.next('HD 110067 e')).toBe('Ensuite : HD 110067 e')
  expect(t.course.departs(course, beside)).toBe('Départ dans 2 h 00, vers une planète tirée au sort.')
  expect(t.course.departs({ ...course, next: 'e', departs: 7265 }, { planet: 'b', left: 65 })).toBe('Départ, après la prochaine escale, dans 2 h 01.')
  expect(t.course.leaving({ ...course, leaving: 'ready' })).toBe('')
  expect(t.course.leaving({ ...course, leaving: 'under_way' })).toContain('pendant un voyage')
  expect(t.course.leaving(course)).toContain('choisissez d’abord une planète')
  expect(t.course.leaving({ ...course, leaving: 'too_soon', wait: 724 })).toBe('Partir maintenant : possible dans 12 min 04.')
  expect([t.course.size, t.course.rank].map((tell) => tell({ planet: 'c', name: 'HD 110067 c', rank: 2, size: 2.388, holds: ['coal'], forgotten: false, clouds: { color: '#e3c98f', band: '#a8794a', bands: 14, waves: 0.25, start: 4.1 } }))).toEqual(['2,4 fois la Terre', '2e depuis l’étoile'])
  const event = { choice: null, who: null, planet: 'HD 110067 e', system: 'HD 110067', speed: null, cells: null } as const
  expect(t.admin.told({ ...event, kind: 'course_chosen' })).toBe('Cap choisi : HD 110067 e')
  expect(t.admin.told({ ...event, kind: 'course_dropped' })).toBe('Cap abandonné : HD 110067 e')
  expect(t.admin.cause({ why: 'player', by: 'a@example.com' })).toBe('décision de a@example.com')
})
it('tells the jump, and why it is not possible', () => {
  const jump = (can: SeenJump['can'], wait = 0, to: SeenJump['to'] = null): SeenJump => ({ can, wait, to, open: [] })
  expect(t.jump(jump('ready'), undefined)).toBe('')
  expect(t.jump(jump('preparing', 28, 'hd136352'), 'HD 136352')).toBe('Saut vers HD 136352 dans 28 s')
  expect(t.jump(jump('jumping', 28, 'hd136352'), 'HD 136352')).toBe('Saut vers HD 136352, arrivée dans 28 s')
  expect((['ready', 'preparing', 'jumping'] as const).map((can) => t.course.jump.why(jump(can)))).toEqual(['', '', ''])
  expect(t.course.jump.why(jump('under_way', 125))).toBe('Sauter : impossible pendant un voyage, arrivée dans 2 min 05.')
  expect(t.course.jump.why(jump('engines_rest', 720))).toBe('Sauter : les moteurs seront prêts dans 12 min 00.')
  const event = { choice: null, who: null, planet: null, system: 'HD 136352', speed: null, cells: null } as const
  expect(t.admin.told({ ...event, kind: 'jump_prepared' })).toBe('Saut préparé vers HD 136352')
  expect(t.admin.told({ ...event, kind: 'jump_called_off' })).toBe('Saut annulé vers HD 136352')
  expect(t.admin.told({ ...event, kind: 'jump_began', planet: 'HD 110067 c', system: 'HD 110067' })).toBe('L’arche saute depuis HD 110067 c')
  expect(t.admin.told({ ...event, kind: 'jump_ended', planet: 'HD 136352 d' })).toBe('L’arche arrive d’un saut près de HD 136352 d')
})
it('tells the speeds, and why they cannot change', () => {
  const course = (slow: SeenSpeed['throttle'], fast: SeenSpeed['throttle'], wait = 0, other = wait): SeenCourse => ({
    stop: 0, next: null, open: [], held: false, departs: 0, recall: 0, leaving: 'under_way', wait: 0, speed: 'cruise',
    speeds: [{ speed: 'slow', throttle: slow, wait }, { speed: 'cruise', throttle: 'same', wait: 0 }, { speed: 'fast', throttle: fast, wait: other }],
  })
  expect([5760, 2880, 1440].map(t.course.lasts)).toEqual(['96 min', '48 min', '24 min'])
  expect(t.course.throttled(course('free', 'free'))).toBe('')
  expect(t.course.throttled(course('bow_turns', 'bow_turns', 42))).toBe('L’arche tourne, réessayez dans 42 s.')
  expect(t.course.throttled(course('engines_rest', 'engines_rest', 252))).toBe('Les moteurs seront prêts dans 4 min 12.')
  expect(t.course.throttled(course('free', 'nears_arrival', 0, 200))).toBe('Rapide : Trop près de l’arrivée, attendez 3 min 20.')
  expect(t.course.throttled(course('engines_rest', 'nears_arrival', 10, 200))).toBe('Lente : Les moteurs seront prêts dans 10 s. Rapide : Trop près de l’arrivée, attendez 3 min 20.')
  expect(t.admin.told({ kind: 'speed_set', choice: null, who: null, planet: null, system: null, speed: 'fast', cells: null })).toBe('Vitesse changée : rapide')
})
it('says why a mark does not fit', () => {
  const refusal = { room: null, least: 0, strips: [] } as const
  expect(t.builder.refused({ ...refusal, why: 'no_floor' }, [])).toBe('Une marque se peint sur du sol, pas sur un mur, la coque ou le vide.')
  expect(t.builder.refused({ ...refusal, why: 'too_many_marks' }, [])).toBe('Il y a déjà 500 marques : gommez-en d’abord.')
})
it('tells the works', () => {
  const event = { choice: null, who: null, planet: null, system: null, speed: null, cells: null } as const
  expect(t.works({ left: 312, hands: 14 })).toBe('Travaux : 312 cellules, 14 au travail')
  expect(t.works({ left: 1, hands: 1 })).toBe('Travaux : 1 cellule, 1 au travail')
  expect(t.admin.told({ ...event, kind: 'works_ordered', cells: 312 })).toBe('Travaux demandés : 312 cellules')
  expect(t.admin.told({ ...event, kind: 'works_ordered', cells: 312, added: 2, rubbed: 1 })).toBe('Travaux demandés : 312 cellules, 2 marques peintes, 1 marque effacée')
  expect(t.admin.told({ ...event, kind: 'works_ordered', cells: 0, added: 1, rubbed: 0 })).toBe('Travaux demandés : 1 marque peinte')
  expect(t.admin.told({ ...event, kind: 'works_ordered', cells: 0, added: 0, rubbed: 0 })).toBe('Travaux demandés : marques dans un autre ordre')
  expect(t.admin.told({ ...event, kind: 'works_done' })).toBe('Les travaux sont finis')
  expect(t.admin.told({ ...event, kind: 'work_taken', who: { name: '', robot: 5 } })).toBe('Robot 5 va travailler')
  expect(t.admin.cause({ why: 'works', by: '' })).toBe('les travaux')
  expect((['hull', 'common', 'brig'] as const).map(t.crew.place)).toEqual(['Coque', 'Salle commune', 'Prison'])
  expect(t.admin.told({ ...event, kind: 'room_chosen', choice: { who: { name: 'Anouk', robot: 0 }, room: 'common' } })).toBe('Anouk choisit la salle commune')
})
it('tells the printers, and who carries', () => {
  const event = { choice: null, who: null, planet: null, system: null, speed: null, cells: null, recipe: 'Acier' } as const
  expect((['recipe_set', 'recipe_dropped', 'printer_began', 'printer_stopped'] as const).map((kind) => t.admin.told({ ...event, kind }))).toEqual([
    'Recette choisie : acier', 'Recette retirée : acier', 'Une imprimante se met en route : acier', 'Une imprimante s’est arrêtée',
  ])
  expect(t.admin.told({ ...event, recipe: null, kind: 'carrying_taken', who: { name: '', robot: 7 } })).toBe('Robot 7 va transporter')
  expect(t.admin.cause({ why: 'lack', by: '', material: 'Charbon' })).toBe('il manque un cube : charbon')
  expect(t.admin.cause({ why: 'full', by: '', material: null })).toBe('la sortie est pleine')
  expect(t.admin.cause({ why: 'printing', by: '' })).toBe('l’impression')
})
it('tells what a capsule does, or why it waits', () => {
  const tell = (state: SeenCapsule['state'], left: number | null = null) => t.capsule.state({ state, left, searching: false })
  expect([tell('goes', 239), tell('loads', 100), tell('comes_back', 9)]).toEqual(['Part vers la planète, retour dans 3 min 59', 'Charge des cubes, retour dans 1 min 40', 'Revient, retour dans 9 s'])
  expect((['unloads', 'ready', 'leaving', 'stopped', 'jump', 'under_way', 'too_late'] as const).map((state) => tell(state))).toEqual([
    'Les robots la vident', 'Prête à partir', 'Va être démontée', 'Arrêtée', 'Attend la fin du saut', 'Attend : l’arche est en voyage', 'Attend : elle ne serait pas revenue avant le départ de l’arche',
  ])
  expect(t.capsule.then({ state: 'loads', stopped: true, held: false, search: 'none', searching: false })).toBe('Elle ne repartira pas ensuite.')
  expect(t.capsule.then({ state: 'loads', stopped: false, held: true, search: 'leaving', searching: false })).toBe('Elle sera ensuite vidée et démontée.')
  expect([t.capsule.then({ state: 'stopped', stopped: true, held: false, search: 'none', searching: false }), t.capsule.then({ state: 'goes', stopped: false, held: false, search: 'none', searching: false })]).toEqual(['', ''])
  expect([t.capsule.cubes({ cubes: 7, hold: 16 }), t.capsule.cubes({ cubes: 24, hold: 24 })]).toEqual(['7 / 16', '24 / 24'])
})
it('tells the capsules in the journal', () => {
  const event = { choice: null, who: null, planet: null, system: null, speed: null, cells: null } as const
  const back = { ...event, kind: 'capsule_back', planet: 'HD 110067 c', system: 'HD 110067' } as const
  expect(t.admin.told({ ...back, material: 'Charbon', cubes: 16 })).toBe('Une capsule revient de HD 110067 c : 16 cubes, charbon')
  expect(t.admin.told({ ...back, material: null, cubes: 0 })).toBe('Une capsule revient de HD 110067 c : 0 cube')
  expect(t.admin.told({ ...event, kind: 'departure_asked', planet: 'HD 110067 c', system: 'HD 110067' })).toBe('Départ demandé vers HD 110067 c')
  expect((['capsule_stopped', 'capsule_freed'] as const).map((kind) => t.admin.told({ ...event, kind }))).toEqual(['Une capsule est arrêtée', 'Une capsule peut repartir'])
  expect(t.admin.cause({ why: 'recall', by: '', material: 'Charbon' })).toBe('rappel avant la fin') // the material is not a lack
  expect(t.admin.cause({ why: 'gathering', by: '' })).toBe('la récolte')
})
it('tells the searches in the journal', () => {
  const event = { choice: null, who: null, planet: 'HD 110067 d', system: 'HD 110067', speed: null, cells: null } as const
  expect(t.admin.told({ ...event, kind: 'search_asked' })).toBe('Fouille demandée sur HD 110067 d')
  expect(t.admin.told({ ...event, kind: 'software_found', software: 'Batterie au lithium' })).toBe('Logiciel trouvé sur HD 110067 d : batterie au lithium')
})
it('tells what a robot carries, and where to', () => {
  const free = { doing: 'walks', thing: null, room: null, site: null } as const
  expect(t.crew.activity({ ...free, thing: 'reserve' }, null)).toBe('Transporte') // on its way to a cube
  expect(t.crew.activity({ ...free, doing: 'carries', thing: 'reserve' }, null)).toBe('Transporte')
  expect(t.crew.activity({ ...free, thing: 'printer' }, 'Charbon')).toBe('Transporte : charbon')
  expect(t.crew.activity({ ...free, doing: 'stays' }, 'Minerai de fer')).toBe('Transporte : minerai de fer') // no reserve for now: it waits with it
  const to = [{ thing: 'reserve' }, { thing: 'printer' }, { room: 'greenhouse' }, { site: { x: 1, z: 1 } }, {}] as const
  expect(to.map((where) => t.crew.tells({ ...free, place: 'corridor', ...where }, null))).toEqual([
    'Transporte, dans le couloir, vers une réserve', 'Transporte, dans le couloir, vers une imprimante', 'Marche, dans le couloir, vers la serre', 'Marche, dans le couloir, vers un chantier', 'Marche, dans le couloir',
  ])
  expect(t.crew.tells({ ...free, doing: 'sleeps', room: 'dormitory', place: 'dormitory' }, null)).toBe('Dort, au dortoir') // no longer on its way
  expect(t.crew.tells({ ...free, thing: 'reserve', place: 'engines' }, 'Acier')).toBe('Transporte : acier, aux moteurs, vers une réserve')
})
it('tells where the cubes are, and writes nothing of where there is none', () => {
  const none = { stock: 0, printers: 0, capsules: 0, robots: 0 }
  expect(t.stock.parts({ stock: 18, printers: 2, capsules: 1, robots: 1 })).toBe('18 en réserve, 2 aux imprimantes, 1 dans une capsule, 1 en route')
  expect(t.stock.parts({ ...none, capsules: 1200 })).toBe('1 200 dans les capsules')
  expect(t.stock.parts(none)).toBe('Rien à bord')
})
it('tells what a printer does, or why it waits', () => {
  const still = { trial: false, left: null, held: false } as const
  expect(t.printer.state({ ...still, state: 'works', left: 12 }, null)).toBe('Imprime, encore 12 s')
  expect(t.printer.state({ ...still, state: 'works', left: 12, trial: true }, null)).toBe('Fait un essai, encore 12 s')
  expect(t.printer.state({ ...still, state: 'works', left: 12, held: true }, null)).toBe('Imprime, encore 12 s, puis se vide avant d’être démontée')
  expect(t.printer.state({ ...still, state: 'none' }, null)).toBe('Sans recette')
  expect(['Minerai de fer', 'Charbon'].map((lacks) => t.printer.state({ ...still, state: 'lacks' }, lacks))).toEqual(['Attend un cube : minerai de fer', 'Attend un cube : charbon'])
  expect(t.printer.state({ ...still, state: 'full' }, null)).toBe('Attend : la sortie est pleine')
  expect(t.printer.state({ ...still, state: 'leaving', held: true }, null)).toBe('Se vide avant d’être démontée')
  expect((['no_goal', 'no_software', 'last_trials'] as const).map((state) => t.printer.state({ ...still, state }, null))).toEqual([
    'Attend un objectif, à choisir dans les technologies', 'Attend un logiciel, à trouver sur un monde oublié', 'Attend : les derniers essais se font sur d’autres imprimantes',
  ])
  expect(t.printer.makes({ name: 'Acier', lasts: 30 }, ['Minerai de fer', 'Charbon'])).toBe('Acier : 1 minerai de fer et 1 charbon, 30 s')
  expect(t.printer.cubes(3)).toBe('3 / 4')
})
it('tells the study in the journal', () => {
  const event = { choice: null, who: null, planet: null, system: null, speed: null, cells: null, technology: 'Outillage' } as const
  expect((['goal_chosen', 'goal_dropped', 'technology_studied', 'printer_began', 'printer_stopped'] as const).map((kind) => t.admin.told({ ...event, kind }))).toEqual([
    'Objectif choisi : outillage', 'Objectif abandonné : outillage', 'Technologie étudiée : outillage', 'Une imprimante se met en route : étude, outillage', 'Une imprimante s’est arrêtée : étude, outillage',
  ])
  expect((['study_set', 'study_dropped'] as const).map((kind) => t.admin.told({ ...event, technology: null, kind }))).toEqual(['Une imprimante va étudier', 'Une imprimante n’étudie plus'])
  expect(t.admin.told({ ...event, technology: null, kind: 'technologies_changed', file: '0123456789ab' })).toBe('Nouveau fichier des technologies : 0123456789ab')
  expect(t.admin.told({ ...event, technology: null, kind: 'systems_changed', file: '0123456789ab' })).toBe('Nouveau fichier des systèmes : 0123456789ab')
  expect((['study', 'software', 'file'] as const).map((why) => t.admin.cause({ why, by: '' }))).toEqual(['l’étude', 'il manque un logiciel, à trouver sur un monde oublié', 'le serveur a démarré avec un autre fichier'])
})
it('tells the six numbers that technologies change, before and after, in real time', () => {
  const change = (number: NumberName, before: number, after: number) => t.technologies.change({ number, before, after })
  expect([change('wall_make_minutes', 30, 20), change('wall_away_minutes', 15, 10), change('capsule_cubes', 16, 24), change('capsule_way_minutes', 60, 30), change('recipe_speed_percent', 100, 150), change('jump_rest_hours', 12, 6)]).toEqual([
    'Construire une cellule de mur, de porte ou d’équipement : 20 s au lieu de 30 s', 'Retirer une cellule de mur, de porte ou d’équipement : 10 s au lieu de 15 s', 'Cubes par trajet d’une capsule : 24 au lieu de 16',
    'Aller d’une capsule, et autant au retour : 30 s au lieu de 1 min 00', 'Vitesse des recettes : 150 % au lieu de 100 %', 'Repos des moteurs après un saut : 6 min 00 au lieu de 12 min 00',
  ])
  expect(change('capsule_cubes', 24, 24)).toBe('Cubes par trajet d’une capsule : 24, sans changement')
})
it('tells the tools, and why a plan is refused', () => {
  expect((['dormitory', 'greenhouse', 'infirmary', 'engines', 'common', 'brig', 'corridor'] as const).map(t.builder.tool)).toEqual(['Dortoir', 'Serre', 'Infirmerie', 'Moteurs', 'Salle commune', 'Prison', 'Effacer'])
  expect([146.25, 0.75, 0].map((size) => t.builder.area('brig', size))).toEqual(['146 m²', 'moins de 1 m²', '0 m²'])
  expect(t.builder.area('corridor', 152)).toBe('Couloir : 152 m²')
  const areas = [{ place: 'dormitory', squareMetres: 6 }, { place: 'engines', squareMetres: 8.75 }] as const
  const small: SeenRefusal = { why: 'too_small', room: 'dormitory', least: 9, strips: [] }
  expect(t.builder.refused(small, areas)).toBe('Trop petit : le dortoir a 6 m², il en faut 9.')
  expect(t.builder.refused({ ...small, room: 'engines' }, areas)).toBe('Trop petit : les moteurs ont 8 m², il en faut 9.')
  // Five cells before a printer do not count: 41 cells, 10.25 square metres.
  expect(t.builder.refused({ ...small, room: 'engines', least: 10.25 }, [{ place: 'engines', squareMetres: 10 }])).toBe('Trop petit : les moteurs ont 10 m², il en faut 11.')
  expect(t.builder.refused({ why: 'cut_off', room: null, least: 0, strips: [] }, areas)).toBe('On ne peut pas aller partout : il manque une porte ou un passage.')
  expect(t.builder.refused({ why: 'no_door', room: null, least: 0, strips: [] }, areas)).toBe('Une porte se pose sur 2 m de mur droit, ou dans une ouverture de 2 m au plus, avec du sol des deux côtés.')
  const why = (why: SeenRefusal['why']) => t.builder.refused({ why, room: null, least: 0, strips: [] }, areas)
  expect((['no_room', 'too_many_things', 'no_access', 'no_reserve', 'no_pad', 'cubes_waiting'] as const).map(why)).toEqual([
    'Un équipement se pose sur 2 × 2 m de sol libre.',
    'Il y a déjà 32 équipements : effacez-en d’abord.',
    'Il faut du sol devant les entrées et la sortie d’une imprimante, et à côté d’une réserve ou d’une capsule.',
    'Une imprimante ou une capsule a besoin d’une réserve à bord.',
    'Une capsule se pose au milieu d’une zone d’atterrissage : peignez-la d’abord, et ne la gommez pas.',
    'Des cubes attendent une réserve : laissez les travaux en finir une d’abord.',
  ])
  expect((['wall', 'door'] as const).map(t.builder.tool)).toEqual(['Mur', 'Porte'])
  expect(t.builder.full(100)).toBe('100 traits au plus : lancez les travaux, ou annulez-en.')
})
