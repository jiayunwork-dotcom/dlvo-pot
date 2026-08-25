// dlvo-pot 前端控制台：所有结果一律来自后端 /api/*，
// 页面不本地重算任何物理量。错误体从后端 JSON 的 error 字段原样展示。
"use strict";

const $ = (id) => document.getElementById(id);

const formFields = [
  "radius_nm", "psi_v", "hamaker_j", "ionic_molar",
  "temperature_k", "h_nm", "h_min_nm", "h_max_nm", "points",
];

function readParams() {
  const o = {};
  for (const id of formFields) {
    const el = $(id);
    if (el.type === "number") {
      o[id] = Number(el.value);
    }
  }
  return o;
}

function showError(msg) {
  const box = $("errorBox");
  box.textContent = "后端错误: " + msg;
  box.classList.remove("hidden");
}

function hideError() {
  $("errorBox").classList.add("hidden");
}

async function postJSON(url, body) {
  hideError();
  const resp = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await resp.json();
  if (!resp.ok || data.ok === false) {
    throw new Error(data.error || ("HTTP " + resp.status));
  }
  return data;
}

async function loadExamples() {
  const resp = await fetch("/api/examples");
  const data = await resp.json();
  const sel = $("exampleSelect");
  sel.innerHTML = "";
  for (const ex of data.examples) {
    const opt = document.createElement("option");
    opt.value = ex.name;
    opt.textContent = ex.name + " — " + ex.description;
    sel.appendChild(opt);
  }
}

async function loadSelectedExample() {
  const name = $("exampleSelect").value;
  if (!name) { return; }
  hideError();
  const resp = await fetch("/api/example?name=" + encodeURIComponent(name));
  const data = await resp.json();
  if (!resp.ok || data.ok === false) {
    showError(data.error || "加载示例失败");
    return;
  }
  const p = data.params;
  if (p.radius_nm !== undefined) $("radius_nm").value = p.radius_nm;
  if (p.psi_v !== undefined) $("psi_v").value = p.psi_v;
  if (p.hamaker_j !== undefined) $("hamaker_j").value = p.hamaker_j;
  if (p.ionic_molar !== undefined) $("ionic_molar").value = p.ionic_molar;
  if (p.temperature_k !== undefined) $("temperature_k").value = p.temperature_k;
}

async function calcV() {
  const p = readParams();
  delete p.h_min_nm; delete p.h_max_nm; delete p.points;
  try {
    const d = await postJSON("/api/v", p);
    $("rDebye").textContent = fmt(d.debye_length_nm);
    $("rVel").textContent = fmt(d.v_el_J);
    $("rVvdW").textContent = fmt(d.v_vdW_J);
    $("rV").textContent = fmt(d.v_J);
    $("rVkT").textContent = fmt(d.v_kT);
    $("rUnits").textContent = d.units;
    $("singleCard").hidden = false;
  } catch (e) {
    showError(e.message);
  }
}

async function calcCurve() {
  const p = readParams();
  delete p.h_nm;
  try {
    const d = await postJSON("/api/curve", p);
    renderBarrier(d);
    renderCurveSvg(d.points);
    $("curveMeta").textContent =
      "Debye 长度 = " + fmt(d.debye_length_nm) + " nm，单位 " + d.units;
    $("curveCard").hidden = false;
  } catch (e) {
    showError(e.message);
  }
}

function renderBarrier(d) {
  const el = $("barrierText");
  if (d.coagulation_prone) {
    el.textContent = "势垒不存在：体系倾向凝聚（全程 V<0 或无正峰）。";
    el.style.color = "var(--err)";
  } else {
    el.textContent = "势垒存在：高度 " + fmt(d.barrier_height_J) + " J（" +
      fmt(d.barrier_height_kT) + " kT），位于 h = " + fmt(d.barrier_h_nm) + " nm。";
    el.style.color = "var(--ok)";
  }
}

function renderCurveSvg(points) {
  const svg = $("curveSvg");
  svg.innerHTML = "";
  if (!points || points.length < 2) {
    showError("曲线数据不足，无法绘制");
    return;
  }
  const W = 680, H = 300, padL = 60, padR = 16, padT = 16, padB = 34;
  let hMin = Infinity, hMax = -Infinity, vMin = Infinity, vMax = -Infinity;
  for (const pt of points) {
    if (pt.h_nm < hMin) hMin = pt.h_nm;
    if (pt.h_nm > hMax) hMax = pt.h_nm;
    if (pt.v_J < vMin) vMin = pt.v_J;
    if (pt.v_J > vMax) vMax = pt.v_J;
  }
  if (vMin === vMax) { vMax = vMin + 1; }
  const x = (h) => padL + (h - hMin) / (hMax - hMin) * (W - padL - padR);
  const y = (v) => padT + (vMax - v) / (vMax - vMin) * (H - padT - padB);

  const ns = "http://www.w3.org/2000/svg";
  function el(name, attrs) {
    const e = document.createElementNS(ns, name);
    for (const k in attrs) e.setAttribute(k, attrs[k]);
    return e;
  }

  // 网格与坐标轴
  for (let i = 0; i <= 4; i++) {
    const t = i / 4;
    const h = hMin + t * (hMax - hMin);
    const v = vMin + t * (vMax - vMin);
    const gx = x(h);
    const gy = y(v);
    svg.appendChild(el("line", { x1: gx, y1: padT, x2: gx, y2: H - padB, stroke: "#eef2f6" }));
    svg.appendChild(el("line", { x1: padL, y1: gy, x2: W - padR, y2: gy, stroke: "#eef2f6" }));
    svg.appendChild(el("text", { x: gx, y: H - 14, "font-size": 11, fill: "#64748b", "text-anchor": "middle" }))
        .textContent = fmt(h);
    svg.appendChild(el("text", { x: padL - 6, y: gy + 4, "font-size": 11, fill: "#64748b", "text-anchor": "end" }))
        .textContent = fmt(v);
  }
  svg.appendChild(el("text", { x: W / 2, y: H - 2, "font-size": 12, fill: "#64748b", "text-anchor": "middle" }))
      .textContent = "间距 h (nm)";
  svg.appendChild(el("text", { x: 14, y: 12, "font-size": 12, fill: "#64748b" }))
      .textContent = "V (J)";

  // V=0 参考线
  if (vMin < 0 && vMax > 0) {
    svg.appendChild(el("line", {
      x1: padL, y1: y(0), x2: W - padR, y2: y(0),
      stroke: "#94a3b8", "stroke-dasharray": "4 3",
    }));
  }

  // 曲线 path
  const d = points.map((pt, i) => (i ? "L" : "M") + x(pt.h_nm) + " " + y(pt.v_J)).join(" ");
  svg.appendChild(el("path", { d, fill: "none", stroke: "#0f6bff", "stroke-width": 2 }));
}

async function runCheck() {
  const p = readParams();
  delete p.h_nm;
  try {
    const d = await postJSON("/api/check", p);
    const list = $("ruleList");
    list.innerHTML = "";
    for (const r of d.rules) {
      const li = document.createElement("li");
      li.className = r.pass ? "pass" : "fail";
      li.textContent = (r.pass ? "PASS " : "FAIL ") + r.name + " — " + r.detail;
      list.appendChild(li);
    }
    $("checkCard").hidden = false;
  } catch (e) {
    showError(e.message);
  }
}

function fmt(v) {
  if (typeof v !== "number" || !isFinite(v)) { return String(v); }
  if (Math.abs(v) >= 1e4 || (Math.abs(v) < 1e-4 && v !== 0)) {
    return v.toExponential(4);
  }
  return v.toPrecision(5);
}

$("loadExampleBtn").addEventListener("click", loadSelectedExample);
$("calcVBtn").addEventListener("click", calcV);
$("calcCurveBtn").addEventListener("click", calcCurve);
$("checkBtn").addEventListener("click", runCheck);

loadExamples().catch((e) => showError(e.message));
