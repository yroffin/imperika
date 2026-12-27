# Spec: Simulation

- There is one world per server. It lives whether someone watches or not, and everyone sees the same.
- The world advances by ticks. One tick is one minute aboard and lasts one real second: a day aboard lasts
  24 real minutes. There is no pause nor speed.
- A new world starts on day 1 at 00:00, at the first start of the server.
- The world and its journal are saved together every 10 seconds, and when the server stops.
- Back after a stop, the server lives the ticks it missed, as if nobody had been watching. Beyond 7 days, the
  rest is lost.
- When the clock of the machine is set back, the world waits for it.
- A saved world that cannot be read stops the start: it is never replaced by a new one. So does another server
  already running on the same world.
- The same seed, presences and orders give the same world. The journal holds them all.

## Voyage

- The ark is in a real system: the star HD 110067, 105 light-years from the Sun, and its six planets, named b to g from
  the closest to the farthest. It never lands nor enters an atmosphere.
- It stays 5 days beside a planet, then takes 2 days to reach another: 2 hours and 48 minutes of real time in all. The
  next planet is drawn by chance among the five others, at the departure.
- It does so alone, watched or not. Nobody aboard chooses, and nothing aboard depends on where the ark is.
- Leaving and arriving are events, with the planet left or reached. Their cause: it was due.
- A new world starts beside planet b, and leaves 5 days later. So does a world saved before there were voyages, 5 days
  after the tick it was saved at: it loses nothing.
- The world only knows its last two voyages: from which planet, to which one, and the ticks of departure and arrival. Where the
  ark, the star and the planets are is computed from the tick to be shown, never saved, and no rule uses it.

### Where things are

- The planets go around the star on round orbits, all in one plane, each at its real distance and pace. Day 1 at 00:00 is the
  Julian date (BJD) 2 459 640. The Sun is in that plane: each planet passes between its star and the Sun at its real dates.
- The deck lies in that plane: the star and the far planets are always at the height of its horizon.
- Beside a planet, the ark follows it at 12 radii from its centre, always on the same side of the ship: behind and below, on the
  left of the view of the opening. The bow keeps the direction of the last voyage.
- At the departure, the bow turns in 30 minutes aboard, the short way, to the line the ark will
  follow at the arrival. The planet to reach is aside at first, by 20 degrees most often and 64 at most, and comes ahead on the way.
- The ark is on the straight line between the two planets, which moves with them: so it leaves one and joins the other gently,
  although they never stop. When that line passes within 3 radii of the centre of the star, about once in 20, it is bent
  around it. The bow does not follow the bend.
- The ark is always above the plane of the planets, by more than 3 radii of any of them: none is ever in the way.
