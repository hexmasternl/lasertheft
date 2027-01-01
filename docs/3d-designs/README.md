# 3D designs

| Part | Status |
|---|---|
| Turret base | First version made for the STS3215; not yet suitable for the MG996R |
| Dome and servo attachment | To design |
| Laser and lidar holder | To design |
| Hub enclosure | To design |

> The base model files are not in this repository yet. They are attached to the original design conversation: one OpenSCAD source, four STL files (shell, lid, keeper, retainer) and two preview images.

## Turret base

A parametric OpenSCAD model: a cylinder 100 mm across and 72 mm tall.

| Part | Print quantity | Function |
|---|---|---|
| Shell | 1 | Holds the batteries, boards and controls |
| Lid | 1 | Holds the servo and closes the base |
| Keeper | 1 | Locks the USB-C charger board |
| Retainer | 2 | Clamps the servo |

### Layout

- **Floor:** a hex pocket holds a ¼"-20 nut for the tripod screw. Insert it from inside, before the batteries.
- **Batteries:** two curved saddles with end stops, and tunnels for a velcro strap.
- **Boards:** grooved slots for the XIAO, Mini560 and BMS.
- **Charger:** rails at the back wall align the USB-C port with a 13 × 7 mm opening. Very bulky plugs may not fit.
- **Front:** holes for the rocker switch, push button and LED.
- **Lid:** a servo cage with the shaft on the centre line, a 12 mm cable hole, and three M3 screws into heat-set inserts.

### Measure before printing

- Servo shaft position. `srv_shaft_from_end` assumes 12 mm for the STS3215.
- Width and thickness of the BMS, charger and Mini560.
- Rocker switch cut-out and push button diameter.

### Printing

PETG, 3–4 walls. Print the shell open side up and the lid upside down.

### Changes for the MG996R

- The body is about 40.7 × 19.7 × 42.9 mm, with the shaft about 10 mm from one end. Measure the actual servo.
- Replace the cage with an opening for the body, and screw the mounting ears to the underside of the lid with M3 or M4 screws.
- The retainers are no longer needed.

## Requirements for the dome

- A bearing carries the weight, so the servo only turns the dome.
- Clear or tinted PETG, or a slot for the beams.
- Laser and lidar are parallel and as close together as possible.
- The laser holder is adjustable, with set screws or a slotted mount, for alignment after assembly.
- Room for a cable loop through a 100° sweep.
