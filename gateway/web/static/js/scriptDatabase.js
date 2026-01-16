document.addEventListener("DOMContentLoaded", () => {
    setupEventListeners();
    loadTables();
});

// Универсальная функция добавления обработчика событий
function addEvent(elementId, event, handler) {
    let el = document.getElementById(elementId);
    if (el) el.addEventListener(event, handler);
}

// Установка обработчиков событий для database.html
function setupEventListeners() {
    addEvent("tableSelect", "change", loadTableData);
    addEvent("applyFilter", "click", applyFilter);
    addEvent("addRecord", "click", addNewRecord);
    addEvent("refreshTable", "click", loadTableData);
}

// Сохранение состояния чекбоксов колонок
document.addEventListener("change", event => {
    if (event.target.matches("#columnCheckboxes input[type='checkbox']")) {
        saveCheckboxState();
    }
});

// Универсальный обработчик кликов по таблице
document.addEventListener("click", handleRowActions);

let dbColumns = [];
let dbPrimaryKey = "id";

// Загрузка списка таблиц
function loadTables() {
    fetch("/api/database/tables")
        .then(response => response.json())
        .then(tables => {
            let select = document.getElementById("tableSelect");
            if (!select) {
                console.error("Ошибка: Элемент #tableSelect не найден!");
                return;
            }

            select.innerHTML = '<option value="">выбрать таблицу</option>';
            tables.forEach(table => {
                let option = document.createElement("option");
                option.value = table;
                option.textContent = table;
                select.appendChild(option);
            });
        })
        .catch(err => {
            console.error("Ошибка загрузки списка таблиц:", err);
            showAlert("Ошибка загрузки списка таблиц.", "danger");
        });
}

// Загрузка данных выбранной таблицы
function loadTableData() {
    let tableName = document.getElementById("tableSelect").value;
    let limit = Number(document.getElementById("limitInput")?.value) || 20;

    if (!tableName) return;

    fetch(`/api/database/${tableName}?limit=${encodeURIComponent(limit)}`)
        .then(response => response.json())
        .then(responseData => {
            let columns = [];
            let data = [];
            let pk = "id";

            if (Array.isArray(responseData)) {
                data = responseData;
                columns = data.length ? Object.keys(data[0]) : [];
            } else {
                columns = responseData.columns || [];
                data = responseData.data || [];
                pk = responseData.primary_key || "id";
            }

            dbColumns = columns;
            dbPrimaryKey = pk;

            generateFilterFields(columns);
            updateDatabaseTable(columns, data);
        })
        .catch(err => {
            console.error("loadTableData error:", err);
            showAlert("Ошибка загрузки данных", "danger");
        });
}

// Обновление таблицы в DOM
function updateDatabaseTable(columns, data) {
    let tableHead = document.getElementById("db-table-head");
    let tableBody = document.getElementById("db-table-body");

    tableHead.innerHTML = "";
    tableBody.innerHTML = "";

    if (!columns || columns.length === 0) {
        showAlert("Ошибка: Колонки не загружены", "danger");
        return;
    }

    let headerRow = document.createElement("tr");
    columns.forEach((colName, index) => {
        let th = document.createElement("th");
        th.textContent = colName;
        th.dataset.index = index;
        th.dataset.column = colName;
        headerRow.appendChild(th);
    });

    let actionTh = document.createElement("th");
    actionTh.textContent = "Действия";
    headerRow.appendChild(actionTh);
    tableHead.appendChild(headerRow);

    data.forEach(row => {
        let tr = document.createElement("tr");

        columns.forEach(colName => {
            let td = document.createElement("td");
            const v = row[colName];
            td.textContent = (v === null || v === undefined) ? "" : String(v);
            td.dataset.column = colName;
            tr.appendChild(td);
        });

        let actionTd = document.createElement("td");
        actionTd.innerHTML = `
            <button class="btn btn-warning btn-sm edit-row">✏</button>
            <button class="btn btn-success btn-sm update-row">✅</button>
            <button class="btn btn-danger btn-sm delete-row">🗑</button>
        `;
        tr.appendChild(actionTd);
        tableBody.appendChild(tr);
    });

    if (data.length === 0) {
        tableBody.innerHTML = `<tr><td colspan="${columns.length + 1}">Нет данных</td></tr>`;
    }

    createColumnControls(columns);
}

// Добавление строки
function addNewRecord() {
    const tableBody = document.getElementById("db-table-body");
    const row = document.createElement("tr");

    const cols = dbColumns || [];
    const pk = dbPrimaryKey || "id";

    cols.forEach(colName => {
        if (colName === pk) return;

        const td = document.createElement("td");
        td.dataset.column = colName;
        td.innerHTML = `<input type="text" class="form-control">`;
        row.appendChild(td);
    });

    const actionTd = document.createElement("td");
    actionTd.innerHTML = `
        <button class="btn btn-primary btn-sm save-row">💾</button>
        <button class="btn btn-danger btn-sm delete-new-row">🗑</button>
    `;
    row.appendChild(actionTd);

    tableBody.appendChild(row);
}

// Функция фильтров
function applyFilter() {
    let tableName = document.getElementById("tableSelect").value;
    let limit = Number(document.getElementById("limitInput")?.value) || 20;

    if (!tableName) return;

    let filters = {};
    document.querySelectorAll(".filter-input").forEach(input => {
        let column = input.dataset.column;
        let value = input.value.trim();
        if (value) filters[column] = value;
    });

    if (Object.keys(filters).length === 0) {
        showAlert("Введите хотя бы один фильтр!", "warning");
        return;
    }

    fetch(`/api/database/${tableName}/filter`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ filters, limit, offset: 0 })
    })
        .then(response => response.json())
        .then(responseData => {
            let columns = [];
            let data = [];
            let pk = dbPrimaryKey || "id";

            if (Array.isArray(responseData)) {
                data = responseData;
                columns = data.length ? Object.keys(data[0]) : [];
            } else {
                columns = responseData.columns || [];
                data = responseData.data || [];
                pk = responseData.primary_key || pk;
            }

            dbColumns = columns;
            dbPrimaryKey = pk;

            updateDatabaseTable(columns, data);
        })
        .catch(err => {
            console.error("applyFilter error:", err);
            showAlert("Ошибка загрузки данных", "danger");
        });
}

// Генерация полей фильтрации
function generateFilterFields(columns) {
    let filterContainer = document.getElementById("filter-container");
    if (!filterContainer) return;

    const btn = document.getElementById("applyFilter");

    filterContainer.innerHTML = "";

    columns.forEach(col => {
        let div = document.createElement("div");
        div.className = "d-flex gap-2 filter-row";

        let input = document.createElement("input");
        input.type = "text";
        input.className = "form-control filter-input form-control-sm";
        input.placeholder = `Фильтр по ${col}`;
        input.dataset.column = col;

        if (["identification", "engine_code", "engine_code_full"].includes(col)) {
            input.classList.add("input-focus");
        }

        div.appendChild(input);
        filterContainer.appendChild(div);
    });

    if (btn) filterContainer.appendChild(btn);
}

// Создание чекбоксов управления колонками
function createColumnControls(columns) {
    let container = document.getElementById("columnCheckboxes");
    container.innerHTML = "";

    const state = JSON.parse(localStorage.getItem("checkboxState") || "{}");

    columns.forEach((col, index) => {
        let label = document.createElement("label");
        label.className = "me-2";

        let checkbox = document.createElement("input");
        checkbox.type = "checkbox";
        checkbox.dataset.index = index;
        checkbox.value = col;

        checkbox.checked = (state[col] !== undefined) ? state[col] : true;

        checkbox.addEventListener("change", toggleColumn);
        checkbox.addEventListener("change", saveCheckboxState);

        label.appendChild(checkbox);
        label.append(` ${col}`);
        container.appendChild(label);

        toggleColumn({ target: checkbox });
    });
}

// Скрытие/отображение колонок
function toggleColumn(event) {
    let table = document.querySelector("table");
    if (!table) return;

    let index = event.target.dataset.index;

    table.querySelectorAll("tr").forEach(row => {
        let cells = row.children;
        if (cells[index]) {
            cells[index].classList.toggle("d-none", !event.target.checked);
        }
    });
}

//обработчик кликов фильтров, действия со строками таблицы
function handleRowActions(event) {
    let target = event.target;

    if (target.id === "applyFilter") {
        applyFilter();
        return;
    }

    let tr = target.closest("tr");
    let tableName = document.getElementById("tableSelect")?.value;
    if (!tr || !tableName) return;

    if (target.classList.contains("edit-row")) toggleEditRow(tr, target);
    if (target.classList.contains("delete-row")) deleteRow(tr, tableName);
    if (target.classList.contains("update-row")) updateRow(tr, tableName);
    if (target.classList.contains("save-row")) saveRow(tr, tableName);
    if (target.classList.contains("delete-new-row")) tr.remove();
}

// Переключение режима редактирования
function toggleEditRow(tr, button) {
    let isEditing = tr.dataset.editing === "true";
    const pk = dbPrimaryKey || "id";

    tr.querySelectorAll('td[data-column]').forEach(td => {
        if (td.dataset.column === pk) return;

        if (isEditing) {
            const input = td.querySelector("input");
            if (input) td.textContent = input.value;
        } else {
            let input = document.createElement("input");
            input.className = "form-control";
            input.value = td.textContent;
            td.innerHTML = "";
            td.appendChild(input);
        }
    });

    button.textContent = isEditing ? "✏" : "🔄";
    tr.dataset.editing = isEditing ? "false" : "true";
}

// Удаление записи
function deleteRow(tr, tableName) {
    const pk = dbPrimaryKey || "id";
    const pkCell = tr.querySelector(`td[data-column="${pk}"]`);
    const id = pkCell ? pkCell.textContent.trim() : "";

    if (!id) return showAlert("Ошибка: отсутствует ключ записи.", "danger");

    fetch(`/api/database/${tableName}/${encodeURIComponent(id)}`, { method: "DELETE" })
        .then(response => {
            if (response.ok) {
                tr.remove();
                showAlert("Запись удалена", "success");
            } else {
                showAlert("Ошибка удаления записи", "danger");
            }
        });
}

// Обновление записи
function updateRow(tr, tableName) {
    const pk = dbPrimaryKey || "id";
    const pkCell = tr.querySelector(`td[data-column="${pk}"]`);
    const id = pkCell ? pkCell.textContent.trim() : "";

    if (!id) return showAlert("Ошибка: отсутствует ключ записи", "danger");

    let data = getRowData(tr);
    fetch(`/api/database/${tableName}/${encodeURIComponent(id)}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data)
    }).then(response => {
        if (response.ok) {
            showAlert("Запись обновлена", "success");
            loadTableData();
        } else {
            showAlert("Ошибка обновления записи", "danger");
        }
    });
}

// Сохранение новой записи
function saveRow(tr, tableName) {
    let data = getRowData(tr);
    fetch(`/api/database/${tableName}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data)
    }).then(response => {
        if (response.ok) {
            showAlert("Запись добавлена!", "success");
            loadTableData();
        } else {
            showAlert("Ошибка добавления!", "danger");
        }
    });
}

// Получение данных из строки
function getRowData(tr) {
    let data = {};
    const pk = dbPrimaryKey || "id";

    tr.querySelectorAll("td[data-column]").forEach(td => {
        const col = td.dataset.column;
        if (!col) return;
        if (col === pk) return;

        const input = td.querySelector("input");
        if (input) data[col] = input.value;
    });

    return data;
}

// Функция запоминания чекбоксов в `cookies`
function saveCheckboxState() {
    let checkboxes = document.querySelectorAll("#columnCheckboxes input[type='checkbox']");
    let state = {};
    checkboxes.forEach(cb => state[cb.value] = cb.checked);
    localStorage.setItem("checkboxState", JSON.stringify(state));
}
