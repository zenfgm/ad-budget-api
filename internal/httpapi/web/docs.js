"use strict";
const el = id => document.getElementById(id);
const ids = {id:"1", eid:"1"};
let current;
let busy = false;

function path() {
  return current.path.replace(/\{(id|eid)\}/g, (_, key) => encodeURIComponent(ids[key]));
}

function preview() {
  el("url").textContent = path();
  el("response").hidden = true;
}

function sample() {
  el("body").value = current.example ? JSON.stringify(current.example, null, 2) : "";
  preview();
}

function choose(item) {
  if (busy) return;
  current = item;
  const {method, meta, example} = item;
  for (const b of el("operations").querySelectorAll("button")) {
    b.setAttribute("aria-pressed", String(b.id === meta.operationId));
  }
  el("summaryTitle").textContent = meta.summary;
  el("method").textContent = method;
  el("method").dataset.method = method;
  el("description").textContent = meta.description;
  el("params").replaceChildren();
  for (const field of meta.parameters || []) {
    const label = document.createElement("label");
    label.textContent = field.description;
    const input = document.createElement("input");
    input.name = field.name;
    input.inputMode = "numeric";
    input.value = ids[field.name];
    input.required = true;
    input.pattern = "[0-9]+";
    input.oninput = () => { ids[field.name] = input.value; preview(); };
    label.append(input);
    el("params").append(label);
  }
  el("payload").hidden = !example;
  el("warning").textContent = method === "GET" ? "" : "Запрос изменит данные в локальной базе.";
  sample();
  el("codeList").replaceChildren();
  for (const [code, info] of Object.entries(meta.responses)) {
    const dt = document.createElement("dt");
    const dd = document.createElement("dd");
    dt.textContent = code;
    dd.textContent = info.description;
    el("codeList").append(dt, dd);
  }
}

function output(status, text, error) {
  el("status").textContent = status;
  el("status").classList.toggle("error", error);
  el("result").textContent = text;
  el("response").hidden = false;
}

async function send(event) {
  event.preventDefault();
  if (busy || !current) return;
  const {method, meta, example} = current;
  const target = path();
  if (method === "DELETE" && !confirm(meta.description + "\nУдалить запись по адресу " + target + "?")) return;
  const options = {method};
  if (example) {
    options.headers = {"Content-Type":"application/json"};
    options.body = el("body").value;
  }
  const controls = document.querySelectorAll("button, input, textarea");
  busy = true;
  controls.forEach(control => control.disabled = true);
  el("response").hidden = true;
  try {
    const res = await fetch(target, options);
    const body = res.status === 204 ? null : await res.json();
    const location = res.headers.get("Location");
    if (res.status === 201) {
      if (meta.operationId === "createCampaign") {
        ids.id = String(body.id);
        ids.eid = "";
      } else ids.eid = String(body.id);
    }
    output(res.status + " " + res.statusText,
      (location ? "Location: " + location + "\n" : "") +
      (body === null ? "Без тела ответа" : JSON.stringify(body, null, 2)), !res.ok);
  } catch {
    output("Нет ответа", "Проверьте, запущен ли сервер.", true);
  } finally {
    busy = false;
    controls.forEach(control => control.disabled = false);
  }
}

async function start() {
  const res = await fetch("/openapi.json");
  if (!res.ok) throw new Error("OpenAPI");
  const spec = await res.json();
  const ops = [];
  for (const [path, methods] of Object.entries(spec.paths)) {
    for (const [method, meta] of Object.entries(methods)) {
      ops.push({path, method:method.toUpperCase(), meta,
        example:meta.requestBody?.content["application/json"].example});
    }
  }
  for (const tag of spec.tags) {
    const title = document.createElement("h2");
    title.textContent = tag.name;
    el("operations").append(title);
    for (const op of ops.filter(entry => entry.meta.tags.includes(tag.name))) {
      const button = document.createElement("button");
      button.dataset.method = op.method;
      button.id = op.meta.operationId;
      const method = document.createElement("b");
      method.textContent = op.method;
      button.append(method, op.meta.summary);
      button.onclick = () => choose(op);
      el("operations").append(button);
    }
  }
  el("info").textContent = "OpenAPI " + spec.openapi + ". Выберите операцию и отправьте запрос на локальный сервер.";
  el("request").onsubmit = send;
  el("body").oninput = preview;
  el("sample").onclick = sample;
  choose(ops[0]);
  el("explorer").hidden = false;
}
start().catch(() => { el("info").textContent = "Не удалось загрузить /openapi.json. Обновите страницу."; });
