let ctx;

const LANDING = {
  miss: { from: 240, to: 680, thud: 86, air: 0.32 },
  obvious: { from: 280, to: 1200, thud: 118, air: 0.48 },
  familiar: { from: 320, to: 1600, thud: 146, air: 0.58 },
  uncommon: { from: 360, to: 2100, thud: 176, air: 0.68 },
  deep: { from: 420, to: 2800, thud: 214, air: 0.8 }
};

function audio() {
  if (!ctx) ctx = new AudioContext();
  if (ctx.state === "suspended") ctx.resume();
  return ctx;
}

function tone(context, { type, frequency, at, attack, sustain, peak }) {
  const osc = context.createOscillator();
  const gain = context.createGain();
  osc.type = type;
  osc.frequency.setValueAtTime(frequency[0], at);
  osc.frequency.exponentialRampToValueAtTime(Math.max(40, frequency[1]), at + attack + sustain);
  gain.gain.setValueAtTime(0.0001, at);
  gain.gain.exponentialRampToValueAtTime(peak, at + attack);
  gain.gain.exponentialRampToValueAtTime(0.0001, at + attack + sustain);
  osc.connect(gain).connect(context.destination);
  osc.start(at);
  osc.stop(at + attack + sustain + 0.02);
}

function whoosh(context, at, from, to, air) {
  const duration = 0.42 + air * 0.35;
  const length = Math.floor(context.sampleRate * duration);
  const buffer = context.createBuffer(1, length, context.sampleRate);
  const data = buffer.getChannelData(0);
  for (let i = 0; i < length; i += 1) data[i] = Math.random() * 2 - 1;
  const source = context.createBufferSource();
  source.buffer = buffer;
  const filter = context.createBiquadFilter();
  filter.type = "bandpass";
  filter.Q.value = 0.85;
  filter.frequency.setValueAtTime(from, at);
  filter.frequency.exponentialRampToValueAtTime(to, at + duration * 0.72);
  const gain = context.createGain();
  gain.gain.setValueAtTime(0.0001, at);
  gain.gain.exponentialRampToValueAtTime(0.045 + air * 0.04, at + 0.06);
  gain.gain.exponentialRampToValueAtTime(0.0001, at + duration);
  source.connect(filter).connect(gain).connect(context.destination);
  source.start(at);
  source.stop(at + duration);
}

export function playTick(urgent) {
  const context = audio();
  const at = context.currentTime;
  tone(context, {
    type: "triangle",
    frequency: urgent ? [980, 720] : [640, 480],
    at,
    attack: 0.003,
    sustain: urgent ? 0.07 : 0.028,
    peak: urgent ? 0.045 : 0.018
  });
}

export function playClick() {
  const context = audio();
  const at = context.currentTime;
  tone(context, { type: "triangle", frequency: [1400, 620], at, attack: 0.008, sustain: 0.045, peak: 0.045 });
}

export function playToss(land) {
  const context = audio();
  const at = context.currentTime;
  const sound = LANDING[land] || LANDING.miss;
  whoosh(context, at, sound.from, sound.to, sound.air);
  tone(context, {
    type: "sine",
    frequency: [sound.from, sound.to * 0.45],
    at,
    attack: 0.03,
    sustain: 0.28 + sound.air * 0.2,
    peak: 0.03
  });
  const landAt = at + 1.12;
  tone(context, {
    type: "sine",
    frequency: [sound.thud, sound.thud * 0.55],
    at: landAt,
    attack: 0.008,
    sustain: 0.14,
    peak: 0.09
  });
}
