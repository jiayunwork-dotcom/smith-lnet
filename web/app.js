"use strict";

const $ = (id) => document.getElementById(id);

const SVG_NS = "http://www.w3.org/2000/svg";
const CENTER = 200;
const RADIUS = 180;

function toSVG(re, im) {
  return { x: CENTER + re * RADIUS, y: CENTER - im * RADIUS };
}

function readForm() {
  return {
    zs: { r: Number($("zs-r").value), x: Number($("zs-x").value) },
    zl: { r: Number($("zl-r").value), x: Number($("zl-x").value) },
    f: Number($("f").value),
    z0: Number($("z0").value),
    topology: $("topology").value,
  };
}

function fillForm(spec) {
  $("zs-r").value = spec.zs.r;
  $("zs-x").value = spec.zs.x;
  $("zl-r").value = spec.zl.r;
  $("zl-x").value = spec.zl.x;
  $("f").value = spec.f;
  $("z0").value = spec.z0;
  $("topology").value = spec.topology || "";
}

function setError(msg) {
  const el = $("error");
  el.hidden = !msg;
  el.textContent = msg || "";
}

async function postJSON(url, body) {
  const res = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  let data = {};
  try {
    data = await res.json();
  } catch (_) {
    data = {};
  }
  if (!res.ok || data.error) {
    throw new Error(data.error || ("HTTP " + res.status));
  }
  return data;
}

function fmtRect(r, x) {
  const sign = x >= 0 ? "+" : "";
  return r.toFixed(3) + " " + sign + x.toFixed(3) + "j Ω";
}

function renderSolutions(solutions) {
  const host = $("solution-list");
  host.innerHTML = "";
  if (!solutions || solutions.length === 0) {
    host.textContent = "无可用解";
    return;
  }
  for (const sol of solutions) {
    const card = document.createElement("article");
    card.className = "solution";
    const elems = sol.elements
      .map((e) => e.text + "（" + e.position + "）")
      .join(" · ");
    const rows = [
      ["拓扑", sol.topology],
      ["分支", sol.branch > 0 ? "+" + sol.branch : String(sol.branch)],
      ["Q", sol.q.toFixed(4)],
      ["元件", elems],
      ["L", sol.lText],
      ["C", sol.cText],
      ["Zin", fmtRect(sol.zin.r, sol.zin.x)],
      ["目标 Zs*", fmtRect(sol.target.r, sol.target.x)],
      ["|Γ_in|", sol.gammaIn.toExponential(3)],
      ["残差 |Zin−Zs*|/|Zs|", sol.residual.toExponential(3)],
    ];
    const table = document.createElement("table");
    for (const [k, v] of rows) {
      const tr = document.createElement("tr");
      const th = document.createElement("th");
      th.textContent = k;
      const td = document.createElement("td");
      td.textContent = v;
      tr.append(th, td);
      table.appendChild(tr);
    }
    card.appendChild(table);
    host.appendChild(card);
  }
}

function addCircle(svg, cx, cy, r, cls) {
  const c = document.createElementNS(SVG_NS, "circle");
  c.setAttribute("cx", cx);
  c.setAttribute("cy", cy);
  c.setAttribute("r", r);
  c.setAttribute("class", cls);
  svg.appendChild(c);
}

function addLine(svg, x1, y1, x2, y2, cls) {
  const l = document.createElementNS(SVG_NS, "line");
  l.setAttribute("x1", x1);
  l.setAttribute("y1", y1);
  l.setAttribute("x2", x2);
  l.setAttribute("y2", y2);
  l.setAttribute("class", cls);
  svg.appendChild(l);
}

function addDot(svg, p, cls, label) {
  const g = document.createElementNS(SVG_NS, "g");
  const c = document.createElementNS(SVG_NS, "circle");
  c.setAttribute("cx", p.x);
  c.setAttribute("cy", p.y);
  c.setAttribute("r", 6);
  c.setAttribute("class", cls);
  g.appendChild(c);
  if (label) {
    const t = document.createElementNS(SVG_NS, "text");
    t.setAttribute("x", p.x + 10);
    t.setAttribute("y", p.y - 10);
    t.setAttribute("class", "label");
    t.textContent = label;
    g.appendChild(t);
  }
  svg.appendChild(g);
}

function drawChart(gamma, chart) {
  const svg = $("smith-svg");
  svg.innerHTML = "";

  const defs = document.createElementNS(SVG_NS, "defs");
  const clip = document.createElementNS(SVG_NS, "clipPath");
  clip.setAttribute("id", "unit-clip");
  const clipCircle = document.createElementNS(SVG_NS, "circle");
  clipCircle.setAttribute("cx", CENTER);
  clipCircle.setAttribute("cy", CENTER);
  clipCircle.setAttribute("r", RADIUS);
  clip.appendChild(clipCircle);
  defs.appendChild(clip);
  svg.appendChild(defs);

  addCircle(svg, CENTER, CENTER, RADIUS, "unit");
  addLine(svg, CENTER - RADIUS, CENTER, CENTER + RADIUS, CENTER, "axis");
  addLine(svg, CENTER, CENTER - RADIUS, CENTER, CENTER + RADIUS, "axis");

  const rc = chart.resistanceCircle;
  addCircle(
    svg,
    CENTER + rc.cx * RADIUS,
    CENTER - rc.cy * RADIUS,
    rc.radius * RADIUS,
    "res-circle"
  );

  if (chart.reactanceCircle) {
    const xc = chart.reactanceCircle;
    const c = document.createElementNS(SVG_NS, "circle");
    c.setAttribute("cx", CENTER + xc.cx * RADIUS);
    c.setAttribute("cy", CENTER - xc.cy * RADIUS);
    c.setAttribute("r", Math.abs(xc.radius * RADIUS));
    c.setAttribute("class", "reac-circle");
    c.setAttribute("clip-path", "url(#unit-clip)");
    svg.appendChild(c);
  }

  const gp = chart.gamma;
  addDot(svg, toSVG(gp.re, gp.im), "gamma-dot", "Γ_L");
  addDot(svg, toSVG(chart.geometric.re, chart.geometric.im), "geo-dot", "圆交点");

  const zn = gamma.z;
  const sign = zn.x >= 0 ? " + " : " − ";
  $("gamma-info").textContent =
    "Γ_L = " +
    gamma.re.toFixed(6) +
    (gamma.im >= 0 ? " + " : " − ") +
    Math.abs(gamma.im).toFixed(6) +
    "j   |Γ_L| = " +
    gamma.mag.toFixed(6) +
    "   归一化 z_L = " +
    zn.r.toFixed(3) +
    sign +
    Math.abs(zn.x).toFixed(3) +
    "j   Z0 = " +
    gamma.z0 +
    " Ω   圆交点偏差 = " +
    chart.deviation.toExponential(2);
}

async function compute() {
  setError("");
  const spec = readForm();
  try {
    const m = await postJSON("/api/match", spec);
    renderSolutions(m.solutions || []);
    const g = await postJSON("/api/gamma", { zl: spec.zl, z0: spec.z0 });
    drawChart(g.gamma, g.chart);
  } catch (err) {
    setError(err.message);
    renderSolutions([]);
  }
}

async function loadExample() {
  setError("");
  try {
    const res = await fetch("/api/example");
    let spec = {};
    try {
      spec = await res.json();
    } catch (_) {
      spec = {};
    }
    if (!res.ok || spec.error) {
      throw new Error(spec.error || ("HTTP " + res.status));
    }
    fillForm(spec);
  } catch (err) {
    setError(err.message);
  }
}

$("match").addEventListener("click", compute);
$("load-example").addEventListener("click", loadExample);

window.addEventListener("DOMContentLoaded", () => {
  loadExample().then(() => compute().catch(() => {}));
});
