export const SOLDIERS = 100;
export const STEP = 5;
export const CASTLES = 5;
const FIELD_SIZE = 10000;

const VALUE_BAG = [4, 6, 8, 10, 12, 15, 18, 22, 28, 36];

export function todayKey(now = new Date()) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "America/New_York",
    year: "numeric",
    month: "2-digit",
    day: "2-digit"
  }).format(now);
  return parts;
}

export function hashDay(day) {
  let h = 2166136261;
  for (let i = 0; i < day.length; i++) {
    h ^= day.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

function mulberry32(seed) {
  let a = seed >>> 0;
  return function rand() {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function castleValues(day) {
  const rand = mulberry32(hashDay(day));
  const pool = VALUE_BAG.slice();
  const values = [];
  while (values.length < CASTLES) {
    const index = Math.floor(rand() * pool.length);
    values.push(pool.splice(index, 1)[0]);
  }
  return values;
}

export function blankArmy() {
  return Array(CASTLES).fill(0);
}

export function armySum(army) {
  return army.reduce((sum, n) => sum + n, 0);
}

export function place(army, index, delta) {
  const next = army.slice();
  const proposed = next[index] + delta;
  if (proposed < 0 || proposed > SOLDIERS) return army;
  if (delta > 0 && armySum(army) + delta > SOLDIERS) return army;
  next[index] = proposed;
  return next;
}

function units(army) {
  return army.map((n) => n / STEP);
}

function fromUnits(parts) {
  return parts.map((n) => n * STEP);
}

function randomSplit(rand, total) {
  const cuts = [0, total];
  for (let i = 0; i < CASTLES - 1; i++) cuts.push(Math.floor(rand() * (total + 1)));
  cuts.sort((a, b) => a - b);
  const parts = [];
  for (let i = 1; i < cuts.length; i++) parts.push(cuts[i] - cuts[i - 1]);
  return parts;
}

function bump(parts, index, amount) {
  const next = parts.slice();
  let left = amount;
  next[index] += amount;
  const donors = next.map((n, i) => i).filter((i) => i !== index).sort((a, b) => next[b] - next[a]);
  for (const donor of donors) {
    if (left <= 0) break;
    const take = Math.min(next[donor], left);
    next[donor] -= take;
    left -= take;
  }
  return next;
}

export function battle(a, b, values) {
  let aScore = 0;
  let bScore = 0;
  for (let i = 0; i < CASTLES; i++) {
    if (a[i] > b[i]) aScore += values[i];
    else if (b[i] > a[i]) bScore += values[i];
  }
  if (aScore > bScore) return "win";
  if (aScore < bScore) return "loss";
  return "draw";
}

function addArmy(map, army, count) {
  const key = army.join(",");
  const existing = map.get(key);
  if (existing) existing.count += count;
  else map.set(key, { army, count });
}

export function fieldFor(day, values) {
  const rand = mulberry32(hashDay(`${day}:field`));
  const richest = values.indexOf(Math.max(...values));
  const order = values.map((value, index) => ({ value, index })).sort((a, b) => b.value - a.value);
  const map = new Map();
  const totalUnits = SOLDIERS / STEP;

  addArmy(map, fromUnits(Array(CASTLES).fill(totalUnits / CASTLES)), 1800);

  const pile = Array(CASTLES).fill(2);
  pile[richest] = totalUnits - 2 * (CASTLES - 1);
  addArmy(map, fromUnits(pile), 2200);

  const topTwo = Array(CASTLES).fill(0);
  topTwo[order[0].index] = 12;
  topTwo[order[1].index] = 8;
  addArmy(map, fromUnits(topTwo), 1400);

  const sweep = Array(CASTLES).fill(0);
  sweep[order[2].index] = 8;
  sweep[order[3].index] = 7;
  sweep[order[4].index] = 5;
  addArmy(map, fromUnits(sweep), 1100);

  const counter = Array(CASTLES).fill(totalUnits / CASTLES);
  counter[richest] = 0;
  counter[order[4].index] += totalUnits / CASTLES;
  addArmy(map, fromUnits(counter), 900);

  let made = 0;
  while (made < 7000) {
    const roll = rand();
    let parts = randomSplit(rand, totalUnits);
    let count = 40 + Math.floor(rand() * 80);
    if (roll < 0.42) {
      parts = bump(parts, richest, 6 + Math.floor(rand() * 6));
      count += 30;
    } else if (roll < 0.62) {
      parts = bump(parts, order[4].index, 4);
      parts = bump(parts, order[3].index, 3);
    }
    if (parts.reduce((s, n) => s + n, 0) !== totalUnits) continue;
    addArmy(map, fromUnits(parts), count);
    made += count;
  }

  const armies = [...map.values()];
  const raw = armies.reduce((sum, item) => sum + item.count, 0);
  const scale = FIELD_SIZE / raw;
  armies.forEach((item) => {
    item.count = Math.max(1, Math.round(item.count * scale));
  });
  let drift = FIELD_SIZE - armies.reduce((sum, item) => sum + item.count, 0);
  armies[armies.length - 1].count += drift;
  return armies.filter((item) => item.count > 0);
}

function recordAgainst(army, opponents, values) {
  let wins = 0;
  let draws = 0;
  let losses = 0;
  const castles = Array.from({ length: CASTLES }, () => ({ won: 0, tied: 0, lost: 0 }));
  for (const other of opponents) {
    const outcome = battle(army, other.army, values);
    const times = other.army.join(",") === army.join(",") ? other.count - 1 : other.count;
    if (times <= 0) continue;
    if (outcome === "win") wins += times;
    else if (outcome === "loss") losses += times;
    else draws += times;
    for (let i = 0; i < CASTLES; i++) {
      if (army[i] > other.army[i]) castles[i].won += times;
      else if (army[i] < other.army[i]) castles[i].lost += times;
      else castles[i].tied += times;
    }
  }
  const fought = wins + draws + losses;
  return { wins, draws, losses, fought, winRate: fought ? wins / fought : 0, castles };
}

export function judge(day, army) {
  const values = castleValues(day);
  const field = fieldFor(day, values);
  const mine = recordAgainst(army, field, values);
  const scored = field.map((entry) => {
    const result = recordAgainst(entry.army, field, values);
    return { army: entry.army, count: entry.count, winRate: result.winRate };
  });
  const better = scored.reduce((sum, entry) => sum + (entry.winRate > mine.winRate ? entry.count : 0), 0);
  const population = FIELD_SIZE + 1;
  const rank = better + 1;
  const average = Array(CASTLES).fill(0);
  for (const entry of field) {
    entry.army.forEach((soldiers, index) => {
      average[index] += soldiers * entry.count;
    });
  }
  for (let i = 0; i < CASTLES; i++) average[i] = Math.round(average[i] / FIELD_SIZE);
  const best = scored.reduce((top, entry) => (entry.winRate > top.winRate ? entry : top));
  return {
    day,
    values,
    army,
    fieldSize: FIELD_SIZE,
    wins: mine.wins,
    draws: mine.draws,
    losses: mine.losses,
    winRate: mine.winRate,
    castles: mine.castles,
    rank,
    population,
    topPercent: (rank / population) * 100,
    average,
    best: best.army,
    bestRate: best.winRate
  };
}

export function shareText(result) {
  const percent = (result.winRate * 100).toFixed(1);
  const line = result.army.join("  ");
  return `Kingdom ${result.day}\n${percent}% of the field\n#${result.rank} / ${result.population}\n\n${line}`;
}
