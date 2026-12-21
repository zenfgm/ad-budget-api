"use strict";
const el = id => document.getElementById(id);
const api = "/api/campaigns";
const money = new Intl.NumberFormat("ru-RU");
let editing = null;

function show(text, error = false) {
  el("message").textContent = text;
  el("message").classList.toggle("error", error);
}

async function request(path = "", method = "GET", data) {
  const options = { method };
  if (data) {
    options.body = JSON.stringify(data);
    options.headers = { "Content-Type": "application/json" };
  }
  const result = await fetch(api + path, options);
  if (result.status === 204) return;
  const body = await result.json();
  if (!result.ok) throw new Error(body.message);
  return body;
}

function resetEditor() {
  editing = null;
  el("form").reset();
  el("heading").textContent = "Новая кампания";
  el("save").textContent = "Создать кампанию";
  el("cancel").hidden = true;
  show("");
}

async function edit(id) {
  const campaign = await request("/" + id);
  editing = id;
  el("heading").textContent = "Изменить кампанию";
  el("title").value = campaign.name;
  el("limit").value = campaign.budget;
  el("save").textContent = "Сохранить";
  el("cancel").hidden = false;
  el("title").focus();
}

async function remove(campaign) {
  if (!confirm("Удалить кампанию «" + campaign.name + "»?")) return;
  await request("/" + campaign.id, "DELETE");
  if (editing === campaign.id) resetEditor();
  show("Кампания удалена.");
  await refresh();
}

async function refresh() {
  const records = await request();
  const list = el("items");
  list.replaceChildren();
  if (!records.length) {
    const empty = document.createElement("p");
    empty.textContent = "Здесь появится ваша первая кампания.";
    list.append(empty);
  }
  for (const c of records) {
    const item = document.createElement("article");
    const row = document.createElement("div");
    row.className = "row";
    const name = document.createElement("strong");
    const limit = document.createElement("span");
    name.textContent = c.name;
    limit.textContent = money.format(c.budget) + " ₸";
    row.append(name, limit);
    const change = document.createElement("button");
    change.textContent = "Изменить";
    change.onclick = () => run(() => edit(c.id));
    const del = document.createElement("button");
    del.className = "danger";
    del.textContent = "Удалить";
    del.onclick = () => run(() => remove(c));
    item.append(row, change, del);
    list.append(item);
  }
}

async function run(action) {
  const controls = document.querySelectorAll("button, input");
  show("");
  try {
    controls.forEach(control => control.disabled = true);
    await action();
  } catch (error) {
    show(error instanceof TypeError ? "Проверьте, запущен ли сервер." : error.message, true);
  } finally {
    controls.forEach(control => control.disabled = false);
  }
}

el("form").onsubmit = event => {
  event.preventDefault();
  run(async () => {
    const data = {name: el("title").value, budget: el("limit").valueAsNumber};
    const id = editing;
    await request(id ? "/" + id : "", id ? "PUT" : "POST", data);
    resetEditor();
    show(id ? "Изменения сохранены." : "Кампания создана.");
    await refresh();
  });
};
el("cancel").onclick = resetEditor;
el("refresh").onclick = () => run(refresh);
run(refresh);
