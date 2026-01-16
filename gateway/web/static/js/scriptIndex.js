document.addEventListener("DOMContentLoaded", () => {
    setupEventListeners();
    loadSitesDropdown();
    loadBrandsDropdown();

    initDebugPanels();
    applyDebugVisibility();
});

// Универсальная функция добавления обработчика событий
function addEvent(elementId, event, handler) {
    let el = document.getElementById(elementId);
    if (el) el.addEventListener(event, handler);
}

// Установка обработчиков событий
function setupEventListeners() {
    addEvent("submitNumberBtn", "click", sendNumber);
    addEvent("submitBtn", "click", sendData);

    addEvent("debugWs", "change", () => {
        applyDebugVisibility();

        if (window.__lastTableResult) {
            updateTables(window.__lastTableResult);
        }
    });
}


// Загрузка сайтов в select
function loadSitesDropdown() {
    fetch("/api/settings/sites")
        .then(response => response.json())
        .then(sites => {
            const menu = document.getElementById("siteDropdownMenu");
            menu.innerHTML = "";

            if (sites.length === 0) {
                menu.innerHTML = "<span class='text-muted'>Сайтов ещё нет</span>";
                return;
            }

            sites.forEach(site => {
                const id = `site-${site.id}`;
                const item = document.createElement("div");
                item.className = "form-check";

                item.innerHTML = `
                    <input class="form-check-input" type="checkbox" value="${site.id}" id="${id}">
                    <label class="form-check-label" for="${id}">${site.site_name}</label>
                `;
                menu.appendChild(item);
            });
        })
        .catch(() => showAlert("Ошибка загрузки сайтов.", "danger"));
}

// Загрузка марок в select
function loadBrandsDropdown() {
    fetch("/api/settings/brands")
        .then(response => response.json())
        .then(brands => {
            const menu = document.getElementById("brandDropdownMenu");
            menu.innerHTML = "";

            if (brands.length === 0) {
                menu.innerHTML = "<span class='text-muted'>Марок ещё нет</span>";
                return;
            }

            brands.forEach(brand => {
                const id = `brand-${brand.id}`;
                const item = document.createElement("div");
                item.className = "form-check";

                item.innerHTML = `
                    <input class="form-check-input" type="checkbox" value="${brand.id}" id="${id}">
                    <label class="form-check-label" for="${id}">${brand.brand}</label>
                `;
                menu.appendChild(item);
            });
        })
        .catch(() => showAlert("Ошибка загрузки марок.", "danger"));
}

// Функция для уведомлений
function showAlert(message, type) {
    let alertBox = document.getElementById("alertBox");
    let alertMessage = document.getElementById("alertMessage");

    if (!alertBox || !alertMessage) {
        console.warn("ALERT:", type, message);
        return;
    }

    alertMessage.textContent = message;
    alertBox.className = `alert alert-${type}`;
    alertBox.classList.remove("d-none");

    setTimeout(() => alertBox.classList.add("d-none"), 5000);
}

// функция для спинера
function showSpinner(show) {
    const spinner = document.getElementById("loadingSpinner");
    if (!spinner) return;
    if (show) {
        spinner.classList.remove('d-none');
    } else {
        spinner.classList.add('d-none');
    }
}

// Отправка табличных данных
function sendData() {
    showSpinner(true);

    let text = document.getElementById("textInput").value.trim();
    if (!text) {
        showSpinner(false);
        return showAlert("Поле ввода пусто", "danger");
    }

    fetch("/api/process", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ text })
    })
        .then(response => response.json())
        .then(data => {
            showSpinner(false);

            if (data.sorted && data.processed) {
                window.__lastTableResult = data;
                updateTables(data);

                document.getElementById("textInput").value = "";
                showAlert("Данные успешно обработаны!", "success");
            } else {
                showAlert("Ошибка загрузки данных.", "danger");
            }
        })
        .catch(() => {
            showSpinner(false);
            showAlert("Ошибка сети.", "danger");
        });
}

// Отправка данных формы (кроме textarea)
function sendNumber(item) {
    showSpinner(true);
    resetProgressBar();
    updateProgressBar(0, "Старт...");

    window.__lastTableResult = null;
    window.__lastPartialResult = null;
    clearTables();
    clearDebugPanels();
    applyDebugVisibility();

    const selectedSites = getSelectedSites();
    const selectedBrands = getSelectedBrands();
    const debugWs = document.getElementById("debugWs")?.checked === true;

    if (!selectedSites.length) {
        showSpinner(false);
        showAlert("Выберите хотя бы один сайт", "warning");
        return;
    }
    if (!selectedBrands.length) {
        showSpinner(false);
        showAlert("Выберите хотя бы одну марку", "warning");
        return;
    }

    let formData;
    if (item instanceof Event || (item && item.isTrusted)) {
        formData = {
            number: document.getElementById("numberInput").value.trim(),
            site_ids: selectedSites,
            brand_ids: selectedBrands,
            url: document.getElementById("urlInput").value.trim(),
            debug_ws: debugWs
        };
    } else if (item) {
        formData = {
            ...item,
            site_ids: selectedSites,
            brand_ids: selectedBrands,
            debug_ws: debugWs
        };
    } else {
        showSpinner(false);
        console.warn("Некорректные данные для отправки", item);
        return;
    }

    fetch("/api/tasks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(formData)
    })
        .then(res => res.json())
        .then(data => {
            console.log("Create job response:", data);

            const jobId = data.job_id;
            if (!jobId) {
                showSpinner(false);
                showAlert("Некорректный ответ сервера (нет job_id).", "danger");
                return;
            }

            openTaskWebSocket(data.ws_url);

        })
        .catch(err => {
            showSpinner(false);
            console.error("Ошибка при создании задачи:", err);
            showAlert("Ошибка сети.", "danger");
        });
}

// Открытие WebSocket
function openTaskWebSocket(wsUrl) {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(`${protocol}//${window.location.host}${wsUrl}`);

    if (window.__activeWs && (window.__activeWs.readyState === WebSocket.OPEN || window.__activeWs.readyState === WebSocket.CONNECTING)) {
        try { window.__activeWs.close(); } catch (_) {}
    }
    window.__activeWs = ws;

    ws.onmessage = (event) => {
        let msg;
        try {
            msg = JSON.parse(event.data);
        } catch (e) {
            console.warn("WS: invalid JSON:", event.data);
            return;
        }

        if (!msg || !msg.type) {
            console.warn("WS: сообщение без типа:", msg);
            return;
        }

        if (isDebugEnabled()) {
            appendWsDebugMessage(event.data);
        }

        if (msg.type === "progress") {
            updateProgressBar(msg.progress, msg.message);
            return;
        }

        if (msg.type === "table_result") {
            showSpinner(false);

            window.__lastTableResult = {
                sorted: msg.sorted || [],
                processed: msg.processed || [],
                table_string: msg.table_string || "",
                depth: msg.depth,
                site_id: msg.site_id
            };

            updateTables(window.__lastTableResult);

            if (isDebugEnabled() && msg.table_string) {
                appendDebugOutputText("TableString:\n" + msg.table_string);
            }

            return;
        }

        if (msg.type === "partial_result") {
            showSpinner(false);

            window.__lastPartialResult = msg;

            if (isDebugEnabled()) {
                const payload = msg.data;
                if (payload && (Array.isArray(payload.Data) || Array.isArray(payload.GeneralData) || payload.DataCode)) {
                    updateOutput(payload);
                } else {
                    updateOutput([]);
                }
            }

            return;
        }

        if (msg.type === "completed") {
            showSpinner(false);

            updateProgressBar(100, "Готово");
            hideProgressBar();

            try { ws.close(); } catch (_) {}
            return;
        }

        if (msg.type === "error") {
            showSpinner(false);
            hideProgressBar();

            const errMsg = msg.message || msg.data?.error || "Ошибка";
            showAlert(errMsg, "danger");

            try { ws.close(); } catch (_) {}
            return;
        }

        console.log("WS: необработанное сообщение:", msg);
    };

    ws.onerror = () => {
        showSpinner(false);
        showAlert("Ошибка соединения", "danger");
    };

    ws.onclose = () => {
        showSpinner(false);
    };
}

function resetProgressBar() {
    const container = document.getElementById("progressContainer");
    const bar = document.getElementById("progressBar");
    const label = document.getElementById("progressLabel");
    const msgEl = document.getElementById("progressMessage");

    if (container) container.classList.add("d-none");
    if (bar) {
        bar.style.width = "0%";
        bar.setAttribute("aria-valuenow", "0");
        bar.textContent = "0%";
    }
    if (label) label.textContent = "0%";
    if (msgEl) msgEl.textContent = "";
}

function updateProgressBar(progress, message) {
    const p = Number(progress ?? 0);
    const safe = Math.max(0, Math.min(100, isNaN(p) ? 0 : p));

    const container = document.getElementById("progressContainer");
    const bar = document.getElementById("progressBar");
    const label = document.getElementById("progressLabel");
    const msgEl = document.getElementById("progressMessage");

    if (container) container.classList.remove("d-none");

    if (bar) {
        bar.style.width = `${safe}%`;
        bar.setAttribute("aria-valuenow", String(safe));
        bar.textContent = `${safe}%`;
    }

    if (label) label.textContent = `${safe}%`;
    if (msgEl) msgEl.textContent = message || "";
}

function hideProgressBar() {
    const container = document.getElementById("progressContainer");
    if (container) container.classList.add("d-none");
}

// Получение списка отмеченных сайтов
function getSelectedSites() {
    return Array.from(document.querySelectorAll('#siteDropdownMenu input[type="checkbox"]:checked'))
        .map(cb => parseInt(cb.value));
}

// Получение списка отмеченных брендов
function getSelectedBrands() {
    return Array.from(document.querySelectorAll('#brandDropdownMenu input[type="checkbox"]:checked'))
        .map(cb => parseInt(cb.value));
}

// Обновление блока вывода
function updateOutput(items) {
    console.log("updateOutput: ", items);
    const catalogList = document.getElementById("output");
    if (!catalogList) return;

    catalogList.innerHTML = "";

    const container = document.createElement("div");
    container.classList.add("catalog-container");

    const hasNotFound = items.Data?.[0]?.not_found;
    const hasGeneralData = Array.isArray(items.GeneralData) && items.GeneralData.length > 0;

    if (hasNotFound) {
        const notFoundBlock = document.createElement("div");
        notFoundBlock.classList.add("catalog-item", "not-found");
        notFoundBlock.textContent = items.Data[0].not_found;
        container.appendChild(notFoundBlock);
    }

    if (hasGeneralData) {
        const generalDataBlock = renderGeneralDataSpoiler(items.GeneralData);
        container.appendChild(generalDataBlock);
    }

    if (Array.isArray(items.Data)) {
        items.Data.forEach(dataItem => {
            if (Array.isArray(dataItem.container)) {
                dataItem.container.forEach(item => {
                    const clickableBlock = document.createElement("div");
                    clickableBlock.classList.add("catalog-item");
                    clickableBlock.innerHTML = `
                        <span><b>${item.title || ""}</b></span>
                        <div>${item.description || ""}</div>
                        <div>${item.part_number || ""}</div>
                    `;
                    clickableBlock.addEventListener("click", () => sendNumber(item));
                    container.appendChild(clickableBlock);
                });
            }
        });
    }

    const processed = items.DataDuplicate?.ProcessedDuplicates;
    if (processed) {
        console.log("Рендер ProcessedDuplicates:", processed);
        const processedDupSpoiler = renderProcessedDuplicates(processed);
        container.appendChild(processedDupSpoiler);
    }

    const global = items.DataDuplicate?.GlobalDuplicates;
    if (global) {
        console.log("Рендер GlobalDuplicates:", global);
        renderGlobalDuplicates(global);
    }

    catalogList.appendChild(container);
}

// Обновление таблиц
function updateTables(data) {
    console.log("updateTables - входные данные:", data);

    if (!data) return;

    // sorted всегда отображаем
    if (data.sorted) {
        updateTable("sortedData", data.sorted, ["Код двигателя", "Кузова"]);
    }

    // processed отображаем только в debug режиме
    if (data.processed) {
        if (isDebugEnabled()) {
            updateTable("processedData", data.processed, ["Модель", "Модификация", "Модиф", "Кузов", "Источник", "Код двигателя"]);
        } else {
            const tbody = document.getElementById("processedData");
            if (tbody) tbody.innerHTML = "";
        }
    }
}

function updateTable(tableId, data, columns) {
    let tableBody = document.getElementById(tableId);
    if (!tableBody) return;

    tableBody.innerHTML = "";

    const safe = (v) => (v === null || v === undefined) ? "" : String(v);

    // сортируем только если есть "Код двигателя"
    if (Array.isArray(data) && data.length > 0 && data[0] && typeof data[0] === "object" && ("Код двигателя" in data[0])) {
        data.sort((a, b) => safe(a["Код двигателя"]).localeCompare(safe(b["Код двигателя"])));
    }

    data.forEach((row, index) => {
        let tr = document.createElement("tr");

        if (index % 2 === 0) {
            tr.classList.add("table-light");
        } else {
            tr.classList.add("table-secondary");
        }

        columns.forEach(col => {
            let td = document.createElement("td");
            td.textContent = safe(row[col]);
            tr.appendChild(td);
        });

        tableBody.appendChild(tr);
    });

    if (tableId === "sortedData" && columns.includes("Код двигателя")) {
        let tr = document.createElement("tr");
        tr.classList.add("table-info");

        let td = document.createElement("td");
        td.setAttribute("colspan", columns.length);

        let engineCodes = data.map(row => safe(row["Код двигателя"])).filter(Boolean).join(" ");
        td.textContent = engineCodes;

        tr.appendChild(td);
        tableBody.appendChild(tr);
    }
}

function renderGeneralDataSpoiler(data) {
    let details = document.createElement("details");
    let summary = document.createElement("summary");
    summary.textContent = "спойлер экзист";
    details.appendChild(summary);

    if (data.length && typeof data[0] === "object" && !data[0].BlockText) {
        data.forEach(entry => {
            Object.entries(entry).forEach(([partName, rows]) => {
                let headerDiv = document.createElement("div");
                headerDiv.className = "data-row header";
                headerDiv.textContent = partName;
                details.appendChild(headerDiv);

                let container = document.createElement("div");
                container.className = "row-container";

                rows.forEach(line => {
                    let row = document.createElement("div");
                    row.className = "row";
                    row.textContent = line;
                    container.appendChild(row);
                });

                details.appendChild(container);
            });
        });
        return details;
    }

    const groups = {};
    data.forEach(item => {
        const blockText = item.BlockText || "Без категории";
        if (!groups[blockText]) groups[blockText] = [];
        groups[blockText].push(item);
    });

    Object.entries(groups).forEach(([blockText, items]) => {
        let headerDiv = document.createElement("div");
        headerDiv.className = "data-row header";
        headerDiv.dataset.id = items[0].BlockTypeId || "";
        headerDiv.textContent = blockText;
        details.appendChild(headerDiv);

        let container = document.createElement("div");
        container.className = "row-container";

        items.forEach(item => {
            let row = document.createElement("div");
            row.className = "row";

            let nameContainer = document.createElement("div");
            nameContainer.className = "name-container";

            let art = document.createElement("div");
            art.className = "art";
            art.textContent = item.CatalogName;

            let partno = document.createElement("div");
            partno.className = "partno";
            partno.textContent = item.PartNumber;

            nameContainer.appendChild(art);
            nameContainer.appendChild(partno);
            row.appendChild(nameContainer);

            const fullUrl = "https://exist.ru" + item.ProdUrl;

            let descr = document.createElement("a");
            descr.className = "descr";
            descr.href = fullUrl;
            descr.target = "_blank";
            descr.textContent = item.Description;
            row.appendChild(descr);

            if (item.InfoHTML) {
                let info = document.createElement("a");
                info.className = "info";
                info.href = fullUrl;
                info.target = "_blank";
                info.innerHTML = item.InfoHTML;
                row.appendChild(info);
            }

            container.appendChild(row);
        });

        details.appendChild(container);
    });

    return details;
}

// Функция для создания спойлера ProcessedDuplicates
function renderProcessedDuplicates(processedDuplicates) {
    const container = document.createElement("details");
    container.open = false;

    const summary = document.createElement("summary");
    summary.textContent = "обработанные таблицы Дубликатов";
    container.appendChild(summary);

    for (const key in processedDuplicates) {
        const details = document.createElement("details");
        details.style.marginLeft = "20px";

        const sum = document.createElement("summary");
        sum.textContent = key;
        details.appendChild(sum);

        const table = document.createElement("table");
        table.className = "table table-striped table-bordered table-sm";
        table.style.margin = "10px";

        const thead = document.createElement("thead");
        const headerRow = document.createElement("tr");

        // Получаем первую строку, чтобы понять, сколько там пар
        const firstLine = processedDuplicates[key][0] || "";
        const columns = firstLine.split("\t");

        // Первый столбец — код
        const thCode = document.createElement("th");
        thCode.textContent = "Код";
        headerRow.appendChild(thCode);

        // Остальные - пары: Модель / Версия
        for (let i = 1; i < columns.length; i += 2) {
            const thModel = document.createElement("th");
            thModel.textContent = "Модель";
            headerRow.appendChild(thModel);

            const thVersion = document.createElement("th");
            thVersion.textContent = "Версия";
            headerRow.appendChild(thVersion);
        }

        thead.appendChild(headerRow);
        table.appendChild(thead);

        const tbody = document.createElement("tbody");

        processedDuplicates[key].forEach(line => {
            const tr = document.createElement("tr");
            const cols = line.split("\t");

            cols.forEach(col => {
                const td = document.createElement("td");
                td.textContent = col;
                tr.appendChild(td);
            });

            tbody.appendChild(tr);
        });

        table.appendChild(tbody);
        details.appendChild(table);
        container.appendChild(details);
    }

    return container;
}

// Функция для создания таблицы GlobalDuplicates
function renderGlobalDuplicates(globalDuplicates) {
    const table = document.getElementById("duplicatesTable");
    if (!table) return;

    const tbody = table.querySelector("tbody");
    if (!tbody) return;

    tbody.innerHTML = "";

    globalDuplicates.forEach(rowStr => {
        const parts = rowStr.split("\t");
        if (parts.length !== 7) return;

        const tr = document.createElement("tr");
        parts.forEach(part => {
            const td = document.createElement("td");
            td.textContent = part;
            tr.appendChild(td);
        });
        tbody.appendChild(tr);
    });

    table.style.display = globalDuplicates.length > 0 ? "table" : "none";

    addGroupedSorting(table);
}

function addGroupedSorting(table) {
    const headers = table.querySelectorAll("thead th");
    let currentSortIndex = -1;
    let ascending = false;

    headers.forEach((th, index) => {
        const arrow = document.createElement("span");
        arrow.className = "sort-arrow";
        th.appendChild(arrow);

        th.style.cursor = "pointer";
        th.addEventListener("click", () => {
            if (currentSortIndex === index) {
                ascending = !ascending;
            } else {
                if (currentSortIndex !== -1) {
                    headers[currentSortIndex].querySelector(".sort-arrow").textContent = "";
                }
                ascending = true;
                currentSortIndex = index;
            }
            arrow.textContent = ascending ? "↑" : "↓";

            const rows = Array.from(table.querySelectorAll("tbody tr"));
            const grouped = [];
            let currentGroup = [];

            rows.forEach(row => {
                const codeCell = row.cells[0].textContent.trim();
                if (codeCell !== "") {
                    if (currentGroup.length > 0) grouped.push(currentGroup);
                    currentGroup = [row];
                } else {
                    currentGroup.push(row);
                }
            });
            if (currentGroup.length > 0) grouped.push(currentGroup);

            const isNumeric = index >= 3;

            grouped.forEach(group => {
                const headerRow = group[0];
                const subRows = group.slice(1);

                subRows.sort((a, b) => {
                    const aVal = a.cells[index]?.textContent.trim() || "";
                    const bVal = b.cells[index]?.textContent.trim() || "";

                    let cmp = 0;
                    if (isNumeric) {
                        const aNum = parseFloat(aVal.replace("%", "").split("/")[0]) || 0;
                        const bNum = parseFloat(bVal.replace("%", "").split("/")[0]) || 0;
                        cmp = aNum - bNum;
                    } else {
                        cmp = aVal.localeCompare(bVal);
                    }
                    return ascending ? cmp : -cmp;
                });

                group.length = 0;
                group.push(headerRow, ...subRows);
            });

            const tbody = table.querySelector("tbody");
            tbody.innerHTML = "";
            grouped.forEach(group => group.forEach(row => tbody.appendChild(row)));

            highlightPercentColumn(table);
        });
    });

    highlightPercentColumn(table);
}

function highlightPercentColumn(table) {
    const rows = table.querySelectorAll("tbody tr");

    rows.forEach(row => {
        const cell = row.cells[3];
        if (!cell) return;

        const val = parseFloat(cell.textContent.replace("%", "")) || 0;
        cell.classList.remove("text-low", "text-high");

        if (val >= 50) {
            cell.classList.add("text-high");
        } else {
            cell.classList.add("text-low");
        }
    });
}

//Debug helpers

function isDebugEnabled() {
    return document.getElementById("debugWs")?.checked === true;
}

function initDebugPanels() {
    const processedTbody = document.getElementById("processedData");
    const processedContainer = processedTbody?.closest(".container.table-container");

    if (!processedContainer) return;

    //  Спойлер для WS сообщений
    if (!document.getElementById("wsDebugPanel")) {
        const details = document.createElement("details");
        details.id = "wsDebugPanel";
        details.open = false;
        details.style.marginTop = "16px";

        const summary = document.createElement("summary");
        summary.textContent = "Debug: WS сообщения";
        details.appendChild(summary);

        const pre = document.createElement("pre");
        pre.id = "wsDebugMessages";
        pre.style.whiteSpace = "pre-wrap";
        pre.style.border = "1px solid #ddd";
        pre.style.padding = "10px";
        pre.style.borderRadius = "6px";
        pre.style.marginTop = "10px";
        pre.textContent = "";
        details.appendChild(pre);

        processedContainer.insertAdjacentElement("afterend", details);
    }

    //  Спойлер для промежуточного debug output
    const out = document.getElementById("output");
    if (out) {
        if (!document.getElementById("debugOutputPanel")) {
            const details = document.createElement("details");
            details.id = "debugOutputPanel";
            details.open = false;
            details.style.marginTop = "16px";

            const summary = document.createElement("summary");
            summary.textContent = "Debug: промежуточные результаты";
            details.appendChild(summary);

            const pre = document.createElement("pre");
            pre.id = "debugOutputText";
            pre.style.whiteSpace = "pre-wrap";
            pre.style.border = "1px solid #ddd";
            pre.style.padding = "10px";
            pre.style.borderRadius = "6px";
            pre.style.marginTop = "10px";
            pre.textContent = "";
            details.appendChild(pre);

            details.appendChild(out);

            const wsPanel = document.getElementById("wsDebugPanel");
            if (wsPanel) {
                wsPanel.insertAdjacentElement("afterend", details);
            } else {
                processedContainer.insertAdjacentElement("afterend", details);
            }
        }
    }
}

function applyDebugVisibility() {
    //  processed table container скрываем если debug выключен
    const processedTbody = document.getElementById("processedData");
    const processedContainer = processedTbody?.closest(".container.table-container");
    if (processedContainer) {
        processedContainer.style.display = isDebugEnabled() ? "" : "none";
    }

    //  debug panels скрываем если debug выключен
    const wsPanel = document.getElementById("wsDebugPanel");
    if (wsPanel) wsPanel.style.display = isDebugEnabled() ? "" : "none";

    const outPanel = document.getElementById("debugOutputPanel");
    if (outPanel) outPanel.style.display = isDebugEnabled() ? "" : "none";

    //  исходный #output скрываем если debug выключен
    const out = document.getElementById("output");
    if (out && !outPanel) out.style.display = isDebugEnabled() ? "" : "none";
}

function appendWsDebugMessage(rawJsonLine) {
    const pre = document.getElementById("wsDebugMessages");
    if (!pre) return;

    const lines = pre.textContent.split("\n");
    if (lines.length > 300) {
        pre.textContent = lines.slice(lines.length - 200).join("\n");
    }
    pre.textContent += (pre.textContent ? "\n" : "") + rawJsonLine;
}

function appendDebugOutputText(text) {
    const pre = document.getElementById("debugOutputText");
    if (!pre) return;
    pre.textContent = text || "";
}

function clearDebugPanels() {
    const ws = document.getElementById("wsDebugMessages");
    if (ws) ws.textContent = "";

    const dbg = document.getElementById("debugOutputText");
    if (dbg) dbg.textContent = "";

    const out = document.getElementById("output");
    if (out) out.innerHTML = "";
}

function clearTables() {
    const sortedBody = document.getElementById("sortedData");
    const processedBody = document.getElementById("processedData");
    if (sortedBody) sortedBody.innerHTML = "";
    if (processedBody) processedBody.innerHTML = "";
}
