"use strict";

const $ = id => document.getElementById(id);
const money = value => new Intl.NumberFormat("ru-RU").format(value) + " ₸";
const pretty = value => JSON.stringify(value, null, 2);
const base = "/api/campaigns";
const campaign = "/{id}";
const expenses = campaign + "/expenses";
const expense = expenses + "/{eid}";
const sample = {name: "Зимняя распродажа", budget: 100000};
const search = amount => ({description: "Поиск", amount});

const steps = [
  {label: "Создать кампанию", method: "POST", path: "", body: sample, status: 201, remaining: 100000,
    hint: "Сервер вернул ID новой кампании и её адрес в заголовке Location."},
  {label: "Добавить расход 30 000 ₸", method: "POST", path: expenses, body: search(30000), status: 201, remaining: 70000,
    hint: "Поле campaign_id связывает расход с созданной кампанией."},
  {label: "Проверить остаток", method: "GET", path: campaign, status: 200, remaining: 70000,
    hint: "Из 100 000 ₸ осталось 70 000 ₸. Попробуем потратить больше."},
  {label: "Запросить ещё 80 000 ₸", method: "POST", path: expenses, body: {description: "Видео", amount: 80000},
    status: 400, code: "limit_exceeded", hint: "Ожидаемый отказ. Не хватает 10 000 ₸. Проверим, что остаток не изменился."},
  {label: "Проверить остаток после отказа", method: "GET", path: campaign, status: 200, remaining: 70000,
    hint: "Остаток по-прежнему равен 70 000 ₸. Сервер отклонил второй расход."},
  {label: "Изменить расход на 40 000 ₸", method: "PUT", path: expense, body: search(40000), status: 200, remaining: 60000,
    hint: "Новая сумма заменила старую. Доступно 60 000 ₸."},
  {label: "Удалить расход", method: "DELETE", path: expense, status: 204, remaining: 100000,
    hint: "Сервер удалил расход. Снова доступен весь лимит."},
  {label: "Удалить кампанию", method: "DELETE", path: campaign, status: 204,
    hint: "Демо удалило свою кампанию. Проверим её прежний адрес."},
  {label: "Запросить удалённую кампанию", method: "GET", path: campaign, status: 404, code: "not_found",
    hint: "Ожидаемый ответ. Кампании больше нет. Все девять шагов пройдены."}
];

let index, campaignId, expenseId;
let busy = false;
let pendingBalance = false;

function drawSteps() {
  $("steps").replaceChildren();
  steps.forEach((step, i) => {
    const row = document.createElement("li");
    const button = document.createElement("button");
    const number = document.createElement("span");
    number.className = "number";
    number.textContent = String(i + 1).padStart(2, "0");
    button.append(number, step.label);
    button.disabled = busy || index !== i;
    if (i === index) button.setAttribute("aria-current", "step");
    if (i < index) {
      button.className = "done";
      const result = document.createElement("small");
      result.textContent = step.status;
      button.append(result);
    }
    button.addEventListener("click", perform);
    row.append(button);
    $("steps").append(row);
  });
  $("repeat").hidden = index !== steps.length;
}

function showRequest(step) {
  const path = base + step.path.replace("{id}", campaignId).replace("{eid}", expenseId);
  $("method").textContent = step.method;
  $("path").textContent = path;
  $("payload").textContent = step.body ? pretty(step.body) : "Без тела запроса";
  return path;
}

function reset() {
  index = 0;
  campaignId = expenseId = null;
  pendingBalance = false;
  $("label").textContent = "Бюджет кампании";
  $("totals").textContent = "";
  $("balance").textContent = "Кампания ещё не создана";
  $("status").textContent = "";
  $("reply").textContent = "Нажмите «Создать кампанию».";
  $("hint").textContent = "Каждый шаг показывает запрос и фактический ответ сервера.";
  showRequest(steps[0]);
  drawSteps();
}

async function checkBalance(step, data) {
  if (!data) {
    const response = await fetch(base + "/" + campaignId, {cache: "no-store"});
    if (!response.ok) throw new Error("Не удалось прочитать остаток.");
    data = await response.json();
  }
  $("label").textContent = "Кампания №" + data.id;
  $("totals").textContent = "Лимит " + money(data.budget) + " · Расходы " + money(data.spent);
  $("balance").textContent = "Остаток " + money(data.remaining);
  if (data.id !== campaignId || data.budget !== sample.budget || data.remaining !== step.remaining ||
      data.spent !== sample.budget - step.remaining) {
    throw new Error("Баланс отличается от ожидаемого. Проверьте данные кампании.");
  }
}

async function perform() {
  if (busy || index >= steps.length) return;
  busy = true;
  drawSteps();
  const step = steps[index];
  $("hint").classList.remove("warning");
  $("hint").textContent = "Запрос выполняется…";
  try {
    // If refreshing the balance failed, retry only the read, never the previous write.
    if (!pendingBalance) {
      const path = showRequest(step);
      const options = {method: step.method, cache: "no-store"};
      if (step.body) {
        options.headers = {"Content-Type": "application/json"};
        options.body = JSON.stringify(step.body);
      }
      $("status").textContent = "";
      $("reply").textContent = "";
      const response = await fetch(path, options);
      $("status").textContent = response.status + " " + response.statusText;
      $("status").classList.toggle("warning", !response.ok);
      const location = response.headers.get("Location");
      const text = await response.text();
      $("reply").textContent = text || "Без тела ответа";
      const data = text ? JSON.parse(text) : null;
      if (data) $("reply").textContent = (location ? "Location: " + location + "\n" : "") + pretty(data);
      if (response.status !== step.status || (step.code && data?.code !== step.code)) {
        throw new Error("Получен неожиданный ответ. Проверьте код и данные запроса.");
      }
      if (step.status === 201) {
        if (!Number.isSafeInteger(data?.id) || data.id < 1 || location !== path + "/" + data.id) {
          throw new Error("Сервер не вернул корректный ID или Location.");
        }
        if (step.path === "") campaignId = data.id;
        else if (data.campaign_id === campaignId) expenseId = data.id;
        else throw new Error("Расход относится к другой кампании.");
      }
      if (step.remaining !== undefined) {
        if (step.path === expense || step.path === expenses) pendingBalance = true;
        else await checkBalance(step, data);
      }
      if (step.method === "DELETE" && step.path === campaign) {
        $("totals").textContent = "";
        $("balance").textContent = "Кампания удалена";
      }
    }
    if (pendingBalance) {
      await checkBalance(step);
      pendingBalance = false;
    }
    $("hint").textContent = step.hint;
    index++;
  } catch (error) {
    const reason = error instanceof TypeError ? "Нет связи с сервером. Проверьте запуск приложения." : error.message;
    $("hint").classList.add("warning");
    $("hint").textContent = reason + (pendingBalance ? " Нажмите тот же шаг, чтобы повторить только проверку остатка." : "");
  } finally {
    busy = false;
    drawSteps();
  }
}

$("repeat").addEventListener("click", reset);
reset();
