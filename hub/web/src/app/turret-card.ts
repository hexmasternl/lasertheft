import { Component, computed, inject, input, signal } from '@angular/core';
import { Hub, Turret } from './hub';

const STATES: Record<Turret['state'], { text: string; level: string }> = {
  registered: { text: 'Starting', level: 'busy' },
  calibrating: { text: 'Calibrating', level: 'busy' },
  calibration_failed: { text: 'Calibration failed', level: 'bad' },
  ready: { text: 'Ready', level: 'good' },
};

// Two lithium cells in series: about 6.8 V is nearly empty.
const LOW_BATTERY_MV = 6800;

@Component({
  selector: 'app-turret-card',
  templateUrl: './turret-card.html',
  styleUrl: './turret-card.css',
})
export class TurretCard {
  protected readonly hub = inject(Hub);
  readonly turret = input.required<Turret>();
  readonly tripped = input(false);

  protected readonly editing = signal(false);
  protected readonly removing = signal(false);

  protected readonly status = computed(() => {
    const turret = this.turret();
    if (!turret.online) return { text: 'Offline', level: 'off' };
    if (this.tripped()) return { text: 'Tripped', level: 'bad' };
    if (!turret.enabled) return { text: 'Disabled', level: 'off' };
    return STATES[turret.state];
  });
  protected readonly battery = computed(() => {
    const mv = this.turret().millivolts;
    return mv ? { text: `${(mv / 1000).toFixed(1)} V`, low: mv < LOW_BATTERY_MV } : null;
  });

  protected async save(event: Event): Promise<void> {
    event.preventDefault();
    const data = new FormData(event.target as HTMLFormElement);
    const saved = await this.hub.update(this.turret().id, {
      name: String(data.get('name')),
      enabled: data.has('enabled'),
      sweepSpeed: Number(data.get('sweepSpeed')),
      pauseMs: Math.round(Number(data.get('pause')) * 1000),
      startAngle: Number(data.get('startAngle')),
    });
    if (saved) {
      this.editing.set(false);
    }
  }
}
