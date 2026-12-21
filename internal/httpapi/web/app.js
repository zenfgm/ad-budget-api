"use strict";
const el = id => document.getElementById(id);
const api = "/api/campaigns";
const money = new Intl.NumberFormat("ru-RU");
const tenge = value => money.format(value) + " ₸";
let campaignId = null;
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
  if (!result.ok) throw new Error("HTTP " + result.status + ". " + body.message);
  return body;
}

function collection(id) {
  return id === null ? "" : "/" + id + "/expenses";
}

function resetEditor() {
  const expenses = campaignId !== null;
  editing = null;
  el("form").reset();
  el("heading").textContent = expenses ? "Новый расход" : "Новая кампания";
  el("titleLabel").textContent = expenses ? "Описание" : "Название";
  el("title").placeholder = expenses ? "Реклама в поиске" : "Зимняя распродажа";
  el("title").maxLength = expenses ? 120 : 80;
  el("limitLabel").textContent = expenses ? "Сумма в тенге" : "Бюджет в тенге";
  el("limit").placeholder = expenses ? "30000" : "100000";
  el("save").textContent = expenses ? "Добавить расход" : "Создать кампанию";
  el("cancel").hidden = true;
  show("");
}

async function edit(id) {
  const record = await request(collection(campaignId) + "/" + id);
  editing = id;
  el("heading").textContent = campaignId === null ? "Изменить кампанию" : "Изменить расход";
  el("title").value = record.name ?? record.description;
  el("limit").value = record.budget ?? record.amount;
  el("save").textContent = "Сохранить";
  el("cancel").hidden = false;
  el("form").scrollIntoView({block: "nearest"});
}

async function remove(record) {
  const question = campaignId === null
    ? "Удалить кампанию «" + record.name + "» и все её расходы?"
    : "Удалить расход «" + record.description + "»?";
  if (!confirm(question)) return;
  await request(collection(campaignId) + "/" + record.id, "DELETE");
  if (editing === record.id) resetEditor();
  show(campaignId === null ? "Кампания удалена." : "Расход удалён.");
  await refresh();
}

function actionButton(label, action, className = "") {
  const button = document.createElement("button");
  button.textContent = label;
  button.className = className;
  button.onclick = () => run(action);
  return button;
}

function renderItem(record) {
  const item = document.createElement("article");
  const row = document.createElement("div");
  row.className = "row";
  const name = document.createElement("strong");
  const amount = document.createElement("span");
  name.textContent = record.name ?? record.description;
  amount.textContent = tenge(record.budget ?? record.amount);
  row.append(name, amount);
  item.append(row);
  if (campaignId === null) {
    const detail = document.createElement("div");
    detail.className = "detail";
    detail.textContent = "Потрачено " + tenge(record.spent) + " · Осталось " + tenge(record.remaining);
    item.append(detail, actionButton("Расходы", () => refresh(record.id), "open"));
  }
  item.append(actionButton("Изменить", () => edit(record.id)),
              actionButton("Удалить", () => remove(record), "danger"));
  return item;
}

async function refresh(next = campaignId) {
  const path = collection(next);
  const expenses = next !== null;
  const campaign = expenses ? await request("/" + next) : null;
  const records = await request(path);
  if (next !== campaignId) {
    campaignId = next;
    resetEditor();
  }
  el("name").textContent = expenses ? campaign.name : "Рекламные кампании";
  el("back").hidden = !expenses;
  el("intro").hidden = expenses;
  el("summary").hidden = !expenses;
  el("json").href = api + path;
  el("listHeading").textContent = expenses ? "Расходы" : "Все кампании";
  if (expenses) {
    for (const field of ["budget", "spent", "remaining"]) {
      el(field).textContent = tenge(campaign[field]);
    }
    el("usage").max = campaign.budget;
    el("usage").value = campaign.spent;
  }
  const list = el("items");
  list.replaceChildren(...records.map(renderItem));
  if (!records.length) {
    const empty = document.createElement("p");
    empty.textContent = expenses ? "В этой кампании пока нет расходов." : "Здесь появится ваша первая кампания.";
    list.append(empty);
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
    const title = el("title").value;
    const amount = el("limit").valueAsNumber;
    const expenses = campaignId !== null;
    const data = expenses ? {description: title, amount} : {name: title, budget: amount};
    const id = editing;
    const path = collection(campaignId) + (id ? "/" + id : "");
    await request(path, id ? "PUT" : "POST", data);
    resetEditor();
    show(id ? "Изменения сохранены." : expenses ? "Расход добавлен." : "Кампания создана.");
    await refresh();
  });
};
el("cancel").onclick = resetEditor;
el("refresh").onclick = () => run(() => refresh());
el("back").onclick = () => run(() => refresh(null));
run(() => refresh());
