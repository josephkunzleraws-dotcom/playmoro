import { useMemo, useState } from "react";
import {
  SOLDIERS,
  STEP,
  armySum,
  blankArmy,
  castleValues,
  judge,
  place,
  shareText,
  todayKey
} from "./game.js";

const SAVE = "kingdom-siege";

export default function App() {
  const day = useMemo(() => todayKey(), []);
  const values = useMemo(() => castleValues(day), [day]);
  const saved = useMemo(() => readSave(day), [day]);
  const [army, setArmy] = useState(saved?.army || blankArmy());
  const [result, setResult] = useState(() => (saved ? judge(day, saved.army) : null));
  const [copied, setCopied] = useState(false);
  const remaining = SOLDIERS - armySum(army);

  function change(index, delta) {
    if (result) return;
    setArmy((current) => place(current, index, delta));
  }

  function launch() {
    if (remaining !== 0 || result) return;
    const next = judge(day, army);
    localStorage.setItem(SAVE, JSON.stringify({ day, army }));
    setResult(next);
  }

  async function copy() {
    if (!result) return;
    const text = shareText(result);
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  return (
    <main>
      <header>
        <p className="mark">Kingdom</p>
        <div className="facts">
          <span>{day}</span>
          <span>{remaining} left</span>
        </div>
      </header>
      <p className="lede">
        Five castles, one hundred soldiers. You take a castle by sending more soldiers than the other army. Points go to the castles you take.
      </p>
      <section className="ridge">
        {values.map((value, index) => (
          <Castle
            key={index}
            index={index}
            value={value}
            soldiers={army[index]}
            locked={Boolean(result)}
            canAdd={remaining >= STEP}
            outcome={result ? castleOutcome(result, index) : ""}
            onChange={(delta) => change(index, delta)}
          />
        ))}
      </section>
      {!result && (
        <div className="actions">
          <button type="button" className="primary" onClick={launch} disabled={remaining !== 0}>
            Launch siege
          </button>
          <button type="button" className="ghost" onClick={() => setArmy(blankArmy())}>
            Reset
          </button>
        </div>
      )}
      {result && <Results result={result} copied={copied} onCopy={copy} />}
    </main>
  );
}

function Castle({ index, value, soldiers, locked, canAdd, outcome, onChange }) {
  const height = 72 + value * 2.2;
  return (
    <article className={`castle ${outcome}`}>
      <p className="worth">+{value}</p>
      <div className="tower" style={{ "--tower-h": `${height}px` }}>
        <span className="flag" style={{ background: flagColor(index) }} />
        <span className="battlement" />
        <span className="door" />
      </div>
      <p className="count">{soldiers}</p>
      <div className="stepper">
        <button type="button" onClick={() => onChange(-STEP)} disabled={locked || soldiers < STEP} aria-label={`Remove ${STEP} soldiers`}>−</button>
        <button type="button" onClick={() => onChange(STEP)} disabled={locked || !canAdd} aria-label={`Add ${STEP} soldiers`}>+</button>
      </div>
    </article>
  );
}

function Results({ result, copied, onCopy }) {
  const percent = (result.winRate * 100).toFixed(1);
  return (
    <section className="results">
      <p className="rate">{percent}%</p>
      <p className="rate-label">of {result.fieldSize.toLocaleString()} commanders</p>
      <dl className="tally">
        <div><dt>Victories</dt><dd>{result.wins.toLocaleString()}</dd></div>
        <div><dt>Draws</dt><dd>{result.draws.toLocaleString()}</dd></div>
        <div><dt>Defeats</dt><dd>{result.losses.toLocaleString()}</dd></div>
      </dl>
      <p className="rank">#{result.rank.toLocaleString()} / {result.population.toLocaleString()} · top {result.topPercent.toFixed(1)}%</p>
      <h2>The field</h2>
      <Allocation caption="Your siege" army={result.army} values={result.values} />
      <Allocation caption="Average siege" army={result.average} values={result.values} />
      <Allocation caption={`Strongest siege · ${(result.bestRate * 100).toFixed(1)}%`} army={result.best} values={result.values} />
      <button type="button" className="primary" onClick={onCopy}>{copied ? "Copied" : "Copy result"}</button>
    </section>
  );
}

function Allocation({ caption, army, values }) {
  const max = Math.max(...army, 1);
  return (
    <div className="alloc">
      <p>{caption}</p>
      <div className="bars">
        {army.map((soldiers, index) => (
          <span key={index} title={`+${values[index]} · ${soldiers}`}>
            <i style={{ height: `${Math.max(8, (soldiers / max) * 100)}%` }} />
            <b>{soldiers}</b>
          </span>
        ))}
      </div>
    </div>
  );
}

function castleOutcome(result, index) {
  const row = result.castles[index];
  if (row.won >= row.lost && row.won > row.tied) return "taken";
  if (row.lost > row.won) return "lost";
  return "tied";
}

function flagColor(index) {
  return ["#e23b2f", "#f0c14a", "#7ec8f5", "#d7a4ff", "#9be38a"][index];
}

function readSave(day) {
  try {
    const saved = JSON.parse(localStorage.getItem(SAVE) || "null");
    if (!saved || saved.day !== day || !Array.isArray(saved.army)) return null;
    return saved;
  } catch {
    return null;
  }
}
