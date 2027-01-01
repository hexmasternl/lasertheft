# Project goal

Build a laser circuit like the ones in heist movies, as a portable game that can be set up anywhere.

Several **turrets** sweep a laser beam through the room. When a player interrupts a beam, the turret signals the **hub**, which sounds the alarm.

## Requirements

- One hub and several turrets, placed at different positions.
- Each turret has a base with the electronics and servo, and a dome on top that carries the beam.
- Each turret sweeps 100°, at its own speed and interval.
- Turrets run on a low-power microcontroller. The hub may be more powerful.
- Communication is wireless.
- The kit is portable: no fixed installation or changes to the room.
- Housings are 3D printed. The base is a round cylinder that fits a standard tripod screw.
- Each turret has an RGB LED, a push button and an on/off rocker switch.
- The laser turns on only after the turret has calibrated and reported ready.

## Typical use

1. Put the turrets on tripods and switch on the hub and turrets.
2. Each turret registers with the hub and measures the empty room.
3. Arm the system from the hub or a phone.
4. Players cross the room without interrupting a beam.
5. An interrupted beam sets off the alarm.

Sweep speed sets the difficulty. If a full pass takes 1–2 seconds, players can slip through while the beam points elsewhere.

## Practical limits

- **Haze is needed to see the beams.** Without it, a laser is only a dot on the wall. Aerosol haze spray is the portable option.
- **Best indoors.** Direct sunlight disturbs the lidar.
- **Typical playing distance is 2–5 m.** The lidar's maximum range is 8 m.
