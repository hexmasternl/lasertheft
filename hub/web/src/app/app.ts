import { Component, computed, effect, inject, signal } from '@angular/core';
import { Hub } from './hub';
import { Siren } from './siren';
import { TurretCard } from './turret-card';

@Component({
  imports: [TurretCard],
  selector: 'app-root',
  styleUrl: './app.css',
  templateUrl: './app.html',
})
export class App {
  protected readonly hub = inject(Hub);
  protected readonly sound = signal(false);

  protected readonly readyCount = computed(
    () => this.hub.state()?.turrets.filter((t) => t.enabled && t.online && t.state === 'ready').length ?? 0,
  );
  protected readonly alarmText = computed(() => {
    const state = this.hub.state();
    if (!state?.alarm) return '';
    const { turretId, angle } = state.alarm;
    if (!turretId) return 'Started manually';
    const name = state.turrets.find((t) => t.id === turretId)?.name ?? turretId;
    return `Beam interrupted at ${name}, ${angle}°`;
  });

  private readonly siren = new Siren();

  constructor() {
    effect(() => this.siren.set(this.sound() && this.hub.connected() && !!this.hub.state()?.alarm));
  }

  protected toggleSound(): void {
    this.siren.unlock();
    this.sound.update((on) => !on);
  }
}
