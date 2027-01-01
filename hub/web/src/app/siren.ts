/** Plays a two-tone siren on this device. */
export class Siren {
  private context?: AudioContext;
  private stopSound?: () => void;

  /** Browsers only allow sound after a user action, so call this from a click. */
  unlock(): void {
    this.context ??= new AudioContext();
    void this.context.resume();
  }

  set(on: boolean): void {
    if (!on) {
      this.stopSound?.();
      this.stopSound = undefined;
      return;
    }
    if (!this.context || this.stopSound) {
      return;
    }
    const tone = this.context.createOscillator();
    const wobble = this.context.createOscillator();
    const depth = this.context.createGain();
    const volume = this.context.createGain();
    tone.type = 'sawtooth';
    tone.frequency.value = 800;
    wobble.type = 'square';
    wobble.frequency.value = 1.5;
    depth.gain.value = 200;
    volume.gain.value = 0.4;
    wobble.connect(depth).connect(tone.frequency);
    tone.connect(volume).connect(this.context.destination);
    tone.start();
    wobble.start();
    this.stopSound = () => {
      tone.stop();
      wobble.stop();
      volume.disconnect();
    };
  }
}
