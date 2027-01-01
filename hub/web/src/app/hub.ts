import { Injectable, signal } from '@angular/core';

export interface TurretSettings {
  name: string;
  enabled: boolean;
  sweepSpeed: number;
  pauseMs: number;
  startAngle: number;
}

export interface Turret extends TurretSettings {
  id: string;
  state: 'registered' | 'calibrating' | 'calibration_failed' | 'ready';
  online: boolean;
  millivolts: number;
}

export interface Snapshot {
  now: string;
  armed: boolean;
  alarm: { turretId: string; angle: number; time: string } | null;
  turrets: Turret[];
  events: { seq: number; time: string; text: string }[];
}

// The hub sends its state at least every 15 seconds.
const SILENCE_LIMIT_MS = 35_000;
const RETRY_MS = 2_000;

/** Connection to the hub: follows its state and sends commands. */
@Injectable({ providedIn: 'root' })
export class Hub {
  readonly state = signal<Snapshot | null>(null);
  readonly connected = signal(false);
  readonly error = signal('');

  /** Difference between this device's clock and the hub's, in milliseconds. */
  private clockOffset = 0;

  constructor() {
    this.connect();
  }

  arm = () => this.send('POST', 'arm');
  disarm = () => this.send('POST', 'disarm');
  soundAlarm = () => this.send('POST', 'alarm');
  resetAlarm = () => this.send('DELETE', 'alarm');
  calibrate = (id: string) => this.send('POST', `turrets/${id}/calibrate`);
  remove = (id: string) => this.send('DELETE', `turrets/${id}`);
  update = (id: string, settings: TurretSettings) => this.send('PUT', `turrets/${id}`, settings);

  localTime(hubTime: string): string {
    return new Date(Date.parse(hubTime) + this.clockOffset).toLocaleTimeString();
  }

  private connect(): void {
    const source = new EventSource('/api/events');
    let watchdog: ReturnType<typeof setTimeout>;
    const reconnect = () => {
      clearTimeout(watchdog);
      source.close();
      this.connected.set(false);
      setTimeout(() => this.connect(), RETRY_MS);
    };
    const expectMessage = () => {
      clearTimeout(watchdog);
      watchdog = setTimeout(reconnect, SILENCE_LIMIT_MS);
    };
    source.onmessage = (message) => {
      const snapshot: Snapshot = JSON.parse(message.data);
      this.clockOffset = Date.now() - Date.parse(snapshot.now);
      this.state.set(snapshot);
      this.connected.set(true);
      expectMessage();
    };
    source.onerror = reconnect;
    expectMessage();
  }

  /** Returns whether the hub accepted the command. */
  private async send(method: string, path: string, body?: unknown): Promise<boolean> {
    this.error.set('');
    try {
      const response = await fetch(`/api/${path}`, {
        method,
        headers: body ? { 'Content-Type': 'application/json' } : undefined,
        body: body ? JSON.stringify(body) : undefined,
      });
      if (response.ok) {
        return true;
      }
      const reply = await response.json().catch(() => null);
      this.error.set(reply?.error ?? `The hub answered with status ${response.status}`);
    } catch {
      this.error.set('The hub cannot be reached');
    }
    return false;
  }
}
