export const WORLD = { w: 960, h: 540 };
export const BALL_R = 9;

export const HOLE = {
  par: 2,
  cup: { x: 730, y: 400, r: 16 },
  tee: { x: 112, y: 108, w: 150, h: 130 },
  polygon: [
    [70, 64],
    [630, 64],
    [630, 196],
    [890, 196],
    [890, 486],
    [410, 486],
    [410, 268],
    [70, 268]
  ]
};

const REST = 0.68;
const FRICTION = 1.12;
const STOP = 14;
export const MAX_PULL = 210;
const MAX_SPEED = 920;
const CAPTURE_R = 7;
const CAPTURE_SPEED = 175;
const LIP_R = 15;
const LIP_SPEED = 340;

export function wallsOf(polygon) {
  const walls = [];
  for (let i = 0; i < polygon.length; i++) {
    const a = polygon[i];
    const b = polygon[(i + 1) % polygon.length];
    const dx = b[0] - a[0];
    const dy = b[1] - a[1];
    const len = Math.hypot(dx, dy);
    walls.push({
      ax: a[0],
      ay: a[1],
      bx: b[0],
      by: b[1],
      nx: -dy / len,
      ny: dx / len
    });
  }
  return walls;
}

export function pointInPoly(x, y, poly) {
  let inside = false;
  for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
    const xi = poly[i][0];
    const yi = poly[i][1];
    const xj = poly[j][0];
    const yj = poly[j][1];
    const cross = yi > y !== yj > y && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi;
    if (cross) inside = !inside;
  }
  return inside;
}

export function inTee(x, y) {
  const tee = HOLE.tee;
  const pad = BALL_R + 4;
  return x >= tee.x + pad && x <= tee.x + tee.w - pad && y >= tee.y + pad && y <= tee.y + tee.h - pad;
}

function closest(px, py, wall) {
  const dx = wall.bx - wall.ax;
  const dy = wall.by - wall.ay;
  const len2 = dx * dx + dy * dy;
  let t = ((px - wall.ax) * dx + (py - wall.ay) * dy) / len2;
  t = Math.max(0, Math.min(1, t));
  return { x: wall.ax + dx * t, y: wall.ay + dy * t };
}

export function shotFrom(ball, mouse) {
  const dx = ball.x - mouse.x;
  const dy = ball.y - mouse.y;
  const dist = Math.hypot(dx, dy);
  if (dist < 12) return null;
  const power = Math.min(dist, MAX_PULL) / MAX_PULL;
  const speed = 180 + power * (MAX_SPEED - 180);
  return { vx: (dx / dist) * speed, vy: (dy / dist) * speed, power };
}

export function stepBall(ball, walls, cup, dt) {
  if (ball.sunk) return ball;
  const drag = Math.exp(-FRICTION * dt);
  let x = ball.x + ball.vx * dt;
  let y = ball.y + ball.vy * dt;
  let vx = ball.vx * drag;
  let vy = ball.vy * drag;

  for (let n = 0; n < 4; n++) {
    let hit = null;
    for (const wall of walls) {
      const c = closest(x, y, wall);
      const dx = x - c.x;
      const dy = y - c.y;
      const dist = Math.hypot(dx, dy);
      if (dist >= BALL_R) continue;
      const depth = BALL_R - dist;
      let nx = wall.nx;
      let ny = wall.ny;
      if (dist > 0.001) {
        const out = dx / dist * wall.nx + dy / dist * wall.ny;
        if (out > 0) {
          nx = dx / dist;
          ny = dy / dist;
        }
      }
      if (!hit || depth > hit.depth) hit = { depth, nx, ny };
    }
    if (!hit) break;
    x += hit.nx * (hit.depth + 0.15);
    y += hit.ny * (hit.depth + 0.15);
    const vn = vx * hit.nx + vy * hit.ny;
    if (vn < 0) {
      vx -= (1 + REST) * vn * hit.nx;
      vy -= (1 + REST) * vn * hit.ny;
    }
  }

  const dx = x - cup.x;
  const dy = y - cup.y;
  const cd = Math.hypot(dx, dy);
  const speed = Math.hypot(vx, vy);
  if (cd < CAPTURE_R && speed < CAPTURE_SPEED) {
    return { x: cup.x, y: cup.y, vx: 0, vy: 0, sunk: true };
  }
  if (cd < LIP_R && cd > 0.001 && speed < LIP_SPEED) {
    const pull = (LIP_R - cd) / LIP_R;
    vx += ((cup.x - x) / cd) * 220 * pull * dt * 60;
    vy += ((cup.y - y) / cd) * 220 * pull * dt * 60;
    vx *= 0.9;
    vy *= 0.9;
  }

  if (Math.hypot(vx, vy) < STOP) {
    vx = 0;
    vy = 0;
  }
  return { x, y, vx, vy, sunk: false };
}

export function createSim() {
  const walls = wallsOf(HOLE.polygon);
  const sim = {
    phase: "place",
    strokes: 0,
    ball: null,
    aim: null,
    walls,
    tick(dt) {
      if (sim.phase !== "rolling" || !sim.ball) return false;
      const before = sim.ball.sunk;
      let left = Math.min(dt, 0.05);
      while (left > 0) {
        const step = Math.min(left, 1 / 180);
        sim.ball = stepBall(sim.ball, walls, HOLE.cup, step);
        left -= step;
        if (sim.ball.sunk) break;
      }
      if (sim.ball.sunk) {
        sim.phase = "sunk";
        return true;
      }
      if (sim.ball.vx === 0 && sim.ball.vy === 0) {
        sim.phase = "aim";
        return true;
      }
      return before !== sim.ball.sunk;
    },
    place(x, y) {
      if (sim.phase !== "place" || !inTee(x, y)) return false;
      sim.ball = { x, y, vx: 0, vy: 0, sunk: false };
      sim.phase = "aim";
      sim.aim = null;
      return true;
    },
    aimAt(x, y) {
      if (sim.phase !== "aim" || !sim.ball) return;
      sim.aim = { x, y };
    },
    shoot(x, y) {
      if (sim.phase !== "aim" || !sim.ball) return false;
      const shot = shotFrom(sim.ball, { x, y });
      if (!shot) return false;
      sim.ball.vx = shot.vx;
      sim.ball.vy = shot.vy;
      sim.strokes += 1;
      sim.phase = "rolling";
      sim.aim = null;
      return true;
    },
    restart() {
      sim.phase = "place";
      sim.strokes = 0;
      sim.ball = null;
      sim.aim = null;
    }
  };
  return sim;
}

export function verdict(strokes, par) {
  if (strokes === 1) return "Hole in one";
  const over = strokes - par;
  if (over === -1) return "Birdie";
  if (over === 0) return "Par";
  if (over === 1) return "Bogey";
  if (over > 1) return `${over} over par`;
  return `${Math.abs(over)} under par`;
}
