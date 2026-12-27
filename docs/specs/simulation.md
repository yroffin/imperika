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
