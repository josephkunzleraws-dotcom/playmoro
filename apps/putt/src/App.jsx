import { useEffect, useRef, useState } from "react";
import { BALL_R, HOLE, MAX_PULL, WORLD, createSim, shotFrom, verdict } from "./physics.js";

function hudCopy(sim) {
  if (sim.phase === "sunk") return verdict(sim.strokes, HOLE.par);
  if (sim.phase === "place") return "Click the dark mat to place the ball.";
  if (sim.phase === "rolling") return "Rolling…";
  return "Pull away from the shot, then release. A longer line hits harder.";
}

export default function App() {
  const canvasRef = useRef(null);
  const simRef = useRef(null);
  if (!simRef.current) simRef.current = createSim();
  const [hud, setHud] = useState(() => ({
    phase: "place",
    strokes: 0,
    line: hudCopy(simRef.current)
  }));

  useEffect(() => {
    const canvas = canvasRef.current;
    const ctx = canvas.getContext("2d");
    const sim = simRef.current;
    let frame = 0;
    let last = performance.now();
    let lastPhase = sim.phase;
    let lastStrokes = sim.strokes;

    const paint = () => {
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      const rect = canvas.getBoundingClientRect();
      const width = Math.max(1, Math.round(rect.width * dpr));
      const height = Math.max(1, Math.round(rect.height * dpr));
      if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
      }
      ctx.setTransform(width / WORLD.w, 0, 0, height / WORLD.h, 0, 0);
      drawCourse(ctx, sim);
    };

    const loop = (now) => {
      const dt = Math.min(0.05, (now - last) / 1000);
      last = now;
      sim.tick(dt);
      paint();
      if (sim.phase !== lastPhase || sim.strokes !== lastStrokes) {
        lastPhase = sim.phase;
        lastStrokes = sim.strokes;
        setHud({ phase: sim.phase, strokes: sim.strokes, line: hudCopy(sim) });
      }
      frame = requestAnimationFrame(loop);
    };
    frame = requestAnimationFrame(loop);
    return () => cancelAnimationFrame(frame);
  }, []);

  function worldPoint(event) {
    const rect = canvasRef.current.getBoundingClientRect();
    return {
      x: ((event.clientX - rect.left) / rect.width) * WORLD.w,
      y: ((event.clientY - rect.top) / rect.height) * WORLD.h
    };
  }

  function onMove(event) {
    const sim = simRef.current;
    const p = worldPoint(event);
    sim.aimAt(p.x, p.y);
  }

  function onUp(event) {
    const sim = simRef.current;
    const p = worldPoint(event);
    if (sim.phase === "place") {
      if (sim.place(p.x, p.y)) {
        setHud({ phase: sim.phase, strokes: sim.strokes, line: hudCopy(sim) });
      }
      return;
    }
    if (sim.shoot(p.x, p.y)) {
      setHud({ phase: sim.phase, strokes: sim.strokes, line: hudCopy(sim) });
    }
  }

  function again() {
    const sim = simRef.current;
    sim.restart();
    setHud({ phase: sim.phase, strokes: sim.strokes, line: hudCopy(sim) });
  }

  return (
    <main>
      <header>
        <p className="mark">Putt</p>
        <div className="facts">
          <span>Hole 1</span>
          <span>Par {HOLE.par}</span>
          <span>{hud.strokes} {hud.strokes === 1 ? "stroke" : "strokes"}</span>
        </div>
      </header>
      <canvas
        ref={canvasRef}
        width={WORLD.w}
        height={WORLD.h}
        aria-label="Mini putt hole"
        onPointerMove={onMove}
        onPointerUp={onUp}
      />
      <p className="line">{hud.line}</p>
      {hud.phase === "sunk" && (
        <button type="button" onClick={again}>Play the hole again</button>
      )}
    </main>
  );
}

function drawCourse(ctx, sim) {
  ctx.clearRect(0, 0, WORLD.w, WORLD.h);
  const poly = HOLE.polygon;

  ctx.beginPath();
  poly.forEach(([x, y], i) => (i ? ctx.lineTo(x, y) : ctx.moveTo(x, y)));
  ctx.closePath();
  ctx.fillStyle = "#1e7a43";
  ctx.fill();
  ctx.lineWidth = 14;
  ctx.strokeStyle = "#c6a15a";
  ctx.stroke();
  ctx.lineWidth = 3;
  ctx.strokeStyle = "#8b6230";
  ctx.stroke();

  ctx.fillStyle = "rgba(8, 50, 24, 0.45)";
  const tee = HOLE.tee;
  roundRect(ctx, tee.x, tee.y, tee.w, tee.h, 10);
  ctx.fill();

  const cup = HOLE.cup;
  ctx.beginPath();
  ctx.arc(cup.x, cup.y, cup.r, 0, Math.PI * 2);
  ctx.fillStyle = "#14120f";
  ctx.fill();
  ctx.lineWidth = 2;
  ctx.strokeStyle = "#efe6d4";
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(cup.x, cup.y);
  ctx.lineTo(cup.x, cup.y - 46);
  ctx.strokeStyle = "#f4f1ea";
  ctx.lineWidth = 2;
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(cup.x, cup.y - 46);
  ctx.lineTo(cup.x + 16, cup.y - 38);
  ctx.lineTo(cup.x, cup.y - 30);
  ctx.closePath();
  ctx.fillStyle = "#e23b2f";
  ctx.fill();

  if (sim.phase === "aim" && sim.ball && sim.aim) {
    const shot = shotFrom(sim.ball, sim.aim);
    if (shot) {
      const reach = 28 + shot.power * MAX_PULL;
      ctx.fillStyle = "#ffe56a";
      for (let d = 18; d < reach; d += 16) {
        const px = sim.ball.x + (shot.vx / Math.hypot(shot.vx, shot.vy)) * d;
        const py = sim.ball.y + (shot.vy / Math.hypot(shot.vx, shot.vy)) * d;
        ctx.beginPath();
        ctx.arc(px, py, 3.2, 0, Math.PI * 2);
        ctx.fill();
      }
    }
  }

  if (sim.ball && !sim.ball.sunk) {
    ctx.beginPath();
    ctx.arc(sim.ball.x, sim.ball.y, BALL_R, 0, Math.PI * 2);
    ctx.fillStyle = "#f7f4ee";
    ctx.fill();
    ctx.beginPath();
    ctx.arc(sim.ball.x - 2.5, sim.ball.y - 2.5, 3, 0, Math.PI * 2);
    ctx.fillStyle = "#ffffff";
    ctx.fill();
  }
}

function roundRect(ctx, x, y, w, h, r) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}
