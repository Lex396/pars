document.addEventListener("DOMContentLoaded", () => {
    loadSites();
    loadCommands();
});

// Обработчик выбора команды и "сайта"
document.addEventListener("change", function (event) {
    if (event.target.classList.contains("command-select")) {
        showCommandTemplate(event);
    }
    if (event.target.classList.contains("site-select")) {
        loadSiteData();
        SiteSelectChange(event)
    }
});

// Обработчики кнопок
document.addEventListener("click", function (event) {
    if (event.target.classList.contains("remove-site-btn")) deleteSite(event);

    if (event.target.classList.contains("add-query-btn")) addQueryRow(event);
    if (event.target.classList.contains("remove-query-btn")) removeQueryRow(event);

    if (event.target.classList.contains("add-command-btn")) addNewCommand(event);
    if (event.target.classList.contains("remove-command-btn")) removeCommand(event);
    if (event.target.classList.contains("save-template-btn")) saveTemplate(event);
    if (event.target.classList.contains("open-template-btn")) openTemplate(event);
    if (event.target.classList.contains("edit-template-btn")) editTemplate(event);

    if (event.target.id && event.target.id.startsWith("expand-json-")) {
        const selectIndex = Number(event.target.id.split("-")[2]);
        const jsonBContainer = document.getElementById(`jsonB-container-${selectIndex}`);

        if (!jsonBContainer) return;

        // Переключение видимости, если уже развернуто — скрывать
        if (jsonBContainer.innerHTML.trim() !== "") {
            jsonBContainer.innerHTML = "";
            return;
        }

        // Вставляем шаблон
        jsonBContainer.innerHTML = createJsonBForm(selectIndex);

        // Загрузка jsonb
        const jsonBInput = document.getElementById(`jsonB-${selectIndex}`);
        if (!jsonBInput || !jsonBInput.value) return;

        try {
            const jsonBData = JSON.parse(jsonBInput.value);
            updateJsonBForm(selectIndex, jsonBData);
        } catch (err) {
            showAlert("Ошибка разбора JSONB: " + err.message, "danger");
        }
    }
    if (event.target.classList.contains("save-json-btn")) {
        const selectIndex = event.target.dataset.index;
        saveJson(selectIndex);

        const jsonBContainer = document.getElementById(`jsonB-container-${selectIndex}`);
        if (jsonBContainer) {
            jsonBContainer.innerHTML = '';
        }
    }

    if (event.target.classList.contains("add-field-btn")) addFieldRow(event);
    if (event.target.classList.contains("remove-field-btn")) removeFieldRow(event);
    if (event.target.classList.contains("add-attr-btn")) addAttrRow(event);
    if (event.target.classList.contains("remove-attr-btn")) removeAttrRow(event);

    if (event.target.classList.contains("add-pattern-btn")) {
        addPatternBlock();
    }
    if (event.target.classList.contains("remove-pattern-btn")) {
        removePatternBlock();
    }

    if (event.target.classList.contains("submit-btn")) {
        let formData = collectFormData();
        sendFormData(formData);
    }

    if (event.target.classList.contains("update-btn")) {
        let formData = collectFormData();
        updateSite(formData);
    }
});


// -----------  SITE  -----------------

// Промежуточное хранилище шаблонов
let templateDataStorage = {};

// хранение команд
let commandsList = [];

// Загрузка списка сайтов
function loadSites() {
    fetch("/api/settings/sites")
        .then(response => response.json())
        .then(sites => {
            console.log(sites);
            const select = document.getElementById("siteSelect");

            if (sites.length === 0) {
                select.innerHTML = '<option value="">Сайтов еще нет</option>';
            }

            sites.forEach(site => {
                const option = document.createElement("option");
                option.value = site.id;
                option.textContent = site.site_name;
                select.appendChild(option);
            });
        })
        .catch(err => {
            console.error("Ошибка загрузки списка сайтов:", err);
            showAlert("Ошибка загрузки списка сайтов.", "danger");
        });
}

// Функция для загрузки команд при загрузке страницы
function loadCommands() {
    fetch('/api/settings/commands')
        .then(response => response.json())
        .then(commands => {
            commandsList = commands;

            updateCommandsInSelect();
        })
        .catch(error => {
            console.error('Ошибка загрузки команд:', error);
        });
}

// Функция для обновления команд в первом паттерн блоке
function updateCommandsInSelect() {
    const commandSelects = document.querySelectorAll('.command-select');
    commandSelects.forEach(selectElement => {
        selectElement.innerHTML = '<option value="">выбрать команду</option>';
        commandsList.forEach(command => {
            const option = document.createElement('option');
            option.value = command.name;
            option.textContent = command.label;
            selectElement.appendChild(option);
        });
    });
}

// Загрузка данных выбранного сайта
function loadSiteData() {
    const siteSelect = document.getElementById("siteSelect");
    const siteId = siteSelect.value;

    fetch(`/api/settings/site/${siteId}`)
        .then(response =>  response.json())
        .then(responseData => {
            console.log("Данные сайта:", responseData);

            templateDataStorage = transformData(responseData);
            console.log("loadSiteData templateDataStorage", templateDataStorage);
            updateForm(responseData);
            updatePatterns(responseData);

        })
        .catch(error => {
            console.error("Ошибка загрузки данных:", error);
            showAlert("Ошибка загрузки данных", "danger");
        });
}

// Заполнение формы данными сайта
function updateForm(data) {
    if (!data || !data.site) {
        console.error("Ошибка: данные отсутствуют или некорректны", data);
        return;
    }

    document.querySelector("input[name='id']").value = data.site.id;
    document.querySelector("input[name='site_name']").value = data.site.site_name;

    if (data.request_period && data.request_period.length > 0) {
        document.querySelector("input[name='from']").value = data.request_period[0].from;
        document.querySelector("input[name='to']").value = data.request_period[0].to;
        document.querySelector("input[name='site_name_id']").value = data.site.id;
    }

    if (data.site_requests && Array.isArray(data.site_requests)) {
        const queryRowsContainer = document.querySelector(".query-rows");
        const existingRows = queryRowsContainer.querySelectorAll(".query-row");

        const rowsToAdd = data.site_requests.length - existingRows.length;
        for (let i = 0; i < rowsToAdd; i++) {
            addQueryRow({ target: queryRowsContainer });
        }

        queryRowsContainer.querySelectorAll(".query-row").forEach((row, index) => {
            if (data.site_requests[index]) {
                row.querySelector("input[name='id']").value = data.site_requests[index].id;
                row.querySelector("input[name='site_name_id']").value = data.site.id;
                row.querySelector("input[name='name']").value = data.site_requests[index].name;
                row.querySelector("input[name='value']").value = data.site_requests[index].value;
                row.querySelector("input[name='depth']").value = data.site_requests[index].depth;
            }
        });
    }
}

function updatePatterns(data) {

    const patternContainer = document.querySelector(".pattern-container");
    let patternBlocks = patternContainer.querySelectorAll(".pattern-block");

    const patterns = data.patterns || [];
    const siteId = data.site ? data.site.id : null;

    for (let i = patternBlocks.length; i < patterns.length; i++) {
        addPatternBlock();
    }

    patternBlocks = patternContainer.querySelectorAll(".pattern-block");

    patterns.forEach((pattern, index) => {
        const block = patternBlocks[index];

        block.querySelector("input[name='id']").value = pattern.id || "";
        block.querySelector("input[name='site_name_id']").value = siteId || "";

        block.querySelector("input[name='name']").value = pattern.name || "";
        block.querySelector("input[name='value']").value = pattern.value || "";
        block.querySelector("input[name='depth']").value = pattern.depth || "";

        const commands = pattern.commands || [];
        const commandSelects = block.querySelectorAll(".command-select");

        for (let i = commandSelects.length; i < commands.length; i++) {
            addNewCommand({ target: block.querySelector(".add-command-btn") });
        }

        block.querySelectorAll(".command-select").forEach((select, selectIndex) => {
            if (commands[selectIndex]) {
                console.log("updatePatterns if", commands[selectIndex])
                const command = commands[selectIndex];
                select.value = command.command_type || "";
                select.dataset.index = command.order_index_id || selectIndex;

                // Добавить jsonb в поле
                const patternName = pattern.name;
                const commandType = command.command_type;
                const jsonBInput = block.querySelector(`#jsonB-${selectIndex}`);

                if (
                    templateDataStorage?.[patternName]?.[selectIndex]?.[commandType]?.jsonb &&
                    jsonBInput
                ) {
                    jsonBInput.value = templateDataStorage[patternName][selectIndex][commandType].jsonb;
                }
            }
        });
    });
}

function updateJsonBForm(selectIndex, jsonBData) {
    if (!jsonBData) return;

    document.getElementById(`type-${selectIndex}`).value = jsonBData.Type || "";
    document.getElementById(`selector-${selectIndex}`).value = jsonBData.selector || "";
    document.getElementById(`container-${selectIndex}`).value = jsonBData.Container || "";
    document.getElementById(`items-${selectIndex}`).value = (jsonBData.Items || []).join(" ");

    const fieldsContainer = document.querySelector(`#jsonB-fields-${selectIndex} .fields`);
    const attributesContainer = document.querySelector(`#jsonB-fields-${selectIndex} .attributes`);

    const fields = jsonBData.Fields || {};
    const attributes = jsonBData.attributes || {};

    // Очистка начальных полей
    fieldsContainer.querySelectorAll(".field-row").forEach(row => row.remove());
    attributesContainer.querySelectorAll(".attr-row").forEach(row => row.remove());

    // Добавить поля из данных
    for (let [name, value] of Object.entries(fields)) {
        const row = document.createElement("div");
        row.className = "row align-items-center field-row mt-3";
        row.innerHTML = `
            <div class="col-md-3">
                <input type="text" class="form-control form-control-sm" name="field-name" placeholder="Field Name" value="${name}">
            </div>
            <div class="col-md-3">
                <input type="text" class="form-control form-control-sm" name="field-value" placeholder="Field Value" value="${value}">
            </div>
            <div class="col-auto">
                <button type="button" class="btn btn-success btn-sm add-field-btn">+</button>
            </div>
        `;
        fieldsContainer.appendChild(row);
    }

    for (let [name, value] of Object.entries(attributes)) {
        const row = document.createElement("div");
        row.className = "row align-items-center attr-row mt-3";
        row.innerHTML = `
            <div class="col-md-3">
                <input type="text" class="form-control form-control-sm" name="attr-name" placeholder="Attr Name" value="${name}">
            </div>
            <div class="col-md-3">
                <input type="text" class="form-control form-control-sm" name="attr-value" placeholder="Attr Value" value="${value}">
            </div>
            <div class="col-auto">
                <button type="button" class="btn btn-success btn-sm add-attr-btn">+</button>
            </div>
        `;
        attributesContainer.appendChild(row);
    }
}

function transformData(data) {
    let storage = {};

    if (!data.patterns) return storage;

    data.patterns.forEach(pattern => {
        if (!pattern.commands) return;

        let patternName = pattern.name;
        storage[patternName] = {};

        pattern.commands.forEach((command, index) => {

            let { command_type, ...filteredCommand } = command;

            delete filteredCommand.id;
            delete filteredCommand.order_index_id;
            delete filteredCommand.pattern_name_id;

            storage[patternName][index] = {
                [command_type]: filteredCommand
            };
        });
    });

    return storage;
}

// обновления кнопок "сайта" для формы
function SiteSelectChange(event) {
    const siteSelect = document.getElementById("siteSelect");
    const removeSiteBtn = document.getElementById("removeSiteBtn");
    const submitBtn = document.querySelector(".submit-btn");

    if (siteSelect.value) {
        removeSiteBtn.classList.remove("d-none");
        submitBtn.classList.remove("submit-btn");
        submitBtn.textContent = "Обновить";
        submitBtn.type = "button";
        submitBtn.classList.add("update-btn");
    } else {
        removeSiteBtn.classList.add("d-none");
        submitBtn.classList.add("submit-btn");
        submitBtn.textContent = "Сохранить";
        submitBtn.type = "submit";
        submitBtn.classList.remove("update-btn");
    }
}

function deleteSite() {
    const siteSelect = document.getElementById("siteSelect");
    const siteId = siteSelect.value;
    if (!confirm("Вы уверены, что хотите удалить этот сайт?")) return;

    fetch(`/api/settings/site/${siteId}`, {
        method: "DELETE",
        headers: { "Content-Type": "application/json" }
    })
        .then(async (response) => {
            const data = await response.json().catch(() => ({}));
            if (!response.ok) {
                throw new Error(data.error || `HTTP ${response.status}`);
            }
            return data;
        })
        .then(data => {
            if (data.ok || data.message) {
                if (data.message) alert(data.message);
                RemoveSite();
                return;
            }
            throw new Error(data.error || "Ошибка при удалении сайта");
        })
        .catch(error => {
            console.error("Ошибка:", error);
            alert("Ошибка при удалении сайта");
        });
}

// Функция удаление "сайта"
function RemoveSite(event) {
    const siteSelect = document.getElementById("siteSelect");
    const removeSiteBtn = document.getElementById("removeSiteBtn");
    const submitBtn = document.querySelector(".update-btn");

    siteSelect.value = "";
    removeSiteBtn.classList.add("d-none");
    submitBtn.textContent = "Сохранить";
}

// -----------  REQUEST  -----------------

// Функция для добавления новой строки запроса
function addQueryRow(event) {
    const queryRowsContainer = event.target.closest(".query-rows");
    const queryRowTemplate = queryRowsContainer.querySelector(".query-row").cloneNode(true);

    queryRowTemplate.querySelectorAll("input").forEach((input) => {
        input.value = "";
    });

    const buttonContainer = queryRowTemplate.querySelector(".col-md-2.d-flex");
    const removeButton = document.createElement("button");
    removeButton.type = "button";
    removeButton.className = "btn btn-danger ms-2 remove-query-btn";
    removeButton.textContent = "-";
    buttonContainer.appendChild(removeButton);

    queryRowsContainer.appendChild(queryRowTemplate);
}

// Функция для удаления строки запроса
function removeQueryRow(event) {
    const queryRow = event.target.closest(".query-row");
    if (queryRow) {
        queryRow.remove();
    }
}

// -----------  PATTERN  -----------------


// Функция добавления нового select
function addNewCommand(event) {
    const commandContainer = event.target.closest(".col-md-3");
    const newCommandContainer = commandContainer.cloneNode(true);
    const newSelect = newCommandContainer.querySelector(".command-select");

    const patternBlock = event.target.closest(".pattern-block");
    const selects = patternBlock.querySelectorAll(".command-select");
    let maxIndex = 0;

    selects.forEach((select) => {
        const index = Number(select.dataset.index);
        if (!isNaN(index)) {
            maxIndex = Math.max(maxIndex, index);
        }
    });

    const newIndex = maxIndex + 1;
    newSelect.dataset.index = newIndex;
    newSelect.value = "";
    newSelect.disabled = false;

    newCommandContainer.querySelectorAll("button").forEach((btn) => btn.remove());
    addButtonsToCommandContainer(newCommandContainer);

    commandContainer.parentNode.appendChild(newCommandContainer);
}

// Добавление кнопок к select
function addButtonsToCommandContainer(container) {
    const addButton = createButton("btn-success", "+", "add-command-btn");
    const removeButton = createButton("btn-danger", "-", "remove-command-btn");
    const openTemplateButton = createButton("btn-info", "📂", "open-template-btn");
    const saveTemplateButton = createButton("btn-primary", "💾", "save-template-btn");
    const editButton = createButton("btn-warning", "✏️", "edit-template-btn");

    container.append(addButton, removeButton, openTemplateButton, saveTemplateButton, editButton);
}

// Функция создания кнопки
function createButton(btnClass, text, className) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `btn ${btnClass} ms-2 ${className}`;
    button.textContent = text;
    return button;
}

// Удаление select
function removeCommand(event) {
    event.target.closest(".col-md-3").remove();
}

// Сохранение шаблона
function saveTemplate(event) {
    console.log("saveTemplate start: ", templateDataStorage)
    const patternRow = event.target.closest(".pattern-row");
    const selectElement = event.target.closest(".col-md-3").querySelector(".command-select");
    const selectedCommand = selectElement.value;

    if (!selectedCommand) {
        showAlert("выбрать команду перед сохранением!", "warning");
        return;
    }

    const patternIndex = patternRow.dataset.index || 0;
    const patternInput = patternRow.querySelector("input[name='name']");
    let patternName = patternInput && patternInput.value.trim() !== "" ? patternInput.value.trim() : `pattern_${patternIndex}`;

    if (!templateDataStorage[patternName]) {
        templateDataStorage[patternName] = {};
    }

    // Новый индекс (максимальный индекс + 1)
    let maxCommandIndex = Math.max(-1, ...Object.keys(templateDataStorage[patternName]).map(Number));
    let commandIndex = maxCommandIndex + 1;


    const formData = {};
    patternRow.querySelectorAll(".command-blocks input").forEach((input) => {
        formData[input.name] = input.value;
    });

    // Сохраняем/обновляем команду
    templateDataStorage[patternName][commandIndex] = {
        [selectedCommand]: formData
    };

    showAlert(`Шаблон для ${selectedCommand} сохранен в ${patternName}!`, "success");

    lockFields(patternRow, true);
    console.log("saveTemplate end: ", templateDataStorage);
}

// Открытие шаблона
function openTemplate(event) {
    console.log("openTemplate start: ", templateDataStorage)
    const button = event.target;
    const commandContainer = button.closest(".col-md-3");
    const selectElement = commandContainer.querySelector(".command-select");
    const selectIndex = Number(selectElement.dataset.index);
    const patternRow = commandContainer.closest(".pattern-row");
    const templateContainer = patternRow.querySelector(".command-blocks");

    const patternIndex = patternRow.dataset.index || 0;

    const patternInput = patternRow.querySelector("input[name='name']");
    const patternName = patternInput && patternInput.value.trim() !== "" ? patternInput.value.trim() : `pattern_${patternIndex}`;

    if (!templateDataStorage[patternName] || !templateDataStorage[patternName][selectIndex]) {
        showAlert(`Шаблон для селекта #${selectIndex} в ${patternName} не найден!`, "danger");
        return;
    }

    const savedData = templateDataStorage[patternName][selectIndex];
    const selectedCommand = Object.keys(savedData)[0];
    const commandData = savedData[selectedCommand];

    templateContainer.innerHTML = "";

    let template = "";
    if (selectedCommand === "ExtractData") {
        template = createExtractDataTemplate(selectIndex);
    } else if (selectedCommand === "FilterData") {
        template = createFilterDataTemplate(selectIndex);
    } else if (selectedCommand === "ExtractHtmlItems") {
        template = createExtractHtmlItemsTemplate(selectIndex);
    } else if (selectedCommand === "GenerateNewRequests") {
        template = createGenerateRequestsTemplate(selectIndex);
    } else if (selectedCommand === "ReturnValue") {
        template = createReturnValueTemplate(selectIndex);
    }



    templateContainer.innerHTML = template;

    const inputs = templateContainer.querySelectorAll("input");
    inputs.forEach((input) => {
        input.value = commandData[input.name] || "";
    });

    showAlert(`Шаблон для ${selectedCommand} загружен в ${patternName}!`, "info");
    lockFields(patternRow, true);
}

// Блокировка/разблокировка всех селектов и полей
function lockFields(patternRow, isLocked) {
    const selectElements = patternRow.querySelectorAll(".command-select");
    const inputs = patternRow.querySelectorAll("input");

    selectElements.forEach((select) => {
        if (!select.classList.contains("new-select")) {
            select.disabled = isLocked;
        }
    });

    inputs.forEach((input) => {
        if (!input.classList.contains("unlockable")) {
            input.disabled = isLocked;
        }
    });
}

// Функция для разблокировки полей при редактировании
function editTemplate(event) {
    console.log("editTemplate start: ", templateDataStorage)
    const button = event.target;
    const commandContainer = button.closest(".col-md-3");
    const selectElement = commandContainer.querySelector(".command-select");
    const patternRow = commandContainer.closest(".pattern-row");

    selectElement.disabled = false;

    const templateContainer = patternRow.querySelector(".command-blocks");
    const inputs = templateContainer.querySelectorAll("input");
    inputs.forEach((input) => {
        if (!input.classList.contains("unlockable")) {
            input.disabled = false;
        }
    });

    console.log("editTemplate end: ", templateDataStorage)
}

// Функция для добавления нового блока паттерн
function addPatternBlock() {
    const container = document.querySelector(".pattern-container");
    const newBlock = document.createElement("div");
    newBlock.classList.add("pattern-block", "mt-3", "block");
    newBlock.innerHTML = `
        <h6>Паттерн</h6>
        <div class="pattern-rows">
            <div class="pattern-row">
                <div class="row g-3 align-items-center">
                    <div class="col-md-2">
                        <input type="hidden" name="id">
                        <input type="hidden" name="site_name_id">
                        <label class="form-label">Имя</label>
                        <input type="text" class="form-control unlockable" name="name" placeholder="имя">
                    </div>
                    <div class="col-md-2">
                        <label class="form-label">Значение</label>
                        <input type="text" class="form-control unlockable" name="value" placeholder="значение">
                    </div>
                    <div class="col-md-2">
                        <label class="form-label">Глубина</label>
                        <input type="text" class="form-control unlockable" name="depth" placeholder="глубина">
                    </div>
                </div>

                <div class="row g-3 mt-3">
                    <div class="col-md-3">
                        <select class="form-select command-select" data-index="0">
                            <option value="">выбрать команду</option>
                            <!-- Динамическое обновление команд из базы -->
                        </select>
                        <button type="button" class="btn btn-success add-command-btn mt-2">+</button>
                        <button type="button" class="btn btn-info open-template-btn mt-2">📂</button>
                        <button type="button" class="btn btn-primary save-template-btn mt-2">💾</button>
                        <button type="button" class="btn btn-warning edit-template-btn mt-2">✏️</button>
                    </div>
                </div>

                <div class="command-blocks mt-3"></div>
            </div>
        </div>
    `;

    container.insertBefore(newBlock, document.querySelector(".add-pattern-btn").parentNode);

    const removeBtn = document.querySelector(".remove-pattern-btn");
    removeBtn.classList.remove("d-none");

    removeBtn.addEventListener("click", function () {
        newBlock.remove();
        updateRemoveButtonVisibility();
    });

    // Подгрузка команд для нового паттерна
    loadCommandsForPattern(newBlock.querySelector(".command-select"));
}

// Функция для подгрузки команд из базы данных в новый блок
function loadCommandsForPattern(selectElement) {
    if (commandsList.length > 0) {
        selectElement.innerHTML = '<option value="">выбрать команду</option>';
        commandsList.forEach(command => {
            const option = document.createElement('option');
            option.value = command.name;
            option.textContent = command.label;
            selectElement.appendChild(option);
        });
    } else {
        console.error("Команды еще не загружены");
    }
}

// Функция для удаления блока и обновления видимости кнопки "-"
function removePatternBlock() {
    const blocks = document.querySelectorAll(".pattern-block");
    if (blocks.length > 1) {
        blocks[blocks.length - 1].remove();
        updateRemoveButtonVisibility();
    }
}

// Функция для скрытия или отображения кнопки "-"
function updateRemoveButtonVisibility() {
    const blocks = document.querySelectorAll(".pattern-block");
    const removeBtn = document.querySelector(".remove-pattern-btn");
    if (blocks.length > 1) {
        removeBtn.classList.remove("d-none");
    } else {
        removeBtn.classList.add("d-none");
    }
}

// Функция для отображения шаблона в зависимости от выбранной команды
function showCommandTemplate(event) {
    const selectedCommand = event.target.value;
    const selectIndex = Number(event.target.dataset.index);
    const patternRow = event.target.closest(".pattern-row");
    const commandBlocks = patternRow.querySelector(".command-blocks");

    commandBlocks.innerHTML = "";

    let template = "";
console.log("showCommandTemplate: ", selectedCommand)
    if (selectedCommand === "ExtractData") {
        template = createExtractDataTemplate(selectIndex);
    } else if (selectedCommand === "FilterData") {
        template = createFilterDataTemplate(selectIndex);
    } else if (selectedCommand === "ExtractHtmlItems") {
        template = createExtractHtmlItemsTemplate(selectIndex);
    } else if (selectedCommand === "GenerateNewRequests") {
        template = createGenerateRequestsTemplate(selectIndex);
    } else if (selectedCommand === "ReturnValue") {
        template = createReturnValueTemplate(selectIndex);
    }

    commandBlocks.innerHTML = template;

    if (
        templateDataStorage[selectIndex] &&
        templateDataStorage[selectIndex][selectedCommand]
    ) {
        const savedData = templateDataStorage[selectIndex][selectedCommand];
        const inputs = commandBlocks.querySelectorAll("input");
        inputs.forEach((input, index) => {
            input.value = savedData[index] || "";
        });
    }
}

function createExtractDataTemplate(selectIndex) {
    return `
       <div class="card p-3 mt-3" data-index="${selectIndex}">
    <h6 class="mb-3">Шаблон для extractData (select #${selectIndex})</h6>
    <div class="row gx-3 gy-2 align-items-center">
        <div class="col-md-3">
            <label for="trigger-${selectIndex}" class="form-label">Trigger</label>
            <input type="text" class="form-control" id="trigger-${selectIndex}" name="trigger">
        </div>
        <div class="col-md-3">
            <label for="start-${selectIndex}" class="form-label">Start</label>
            <input type="text" class="form-control" id="start-${selectIndex}" name="start">
        </div>
        <div class="col-md-3">
            <label for="ending-${selectIndex}" class="form-label">ending</label>
            <input type="text" class="form-control" id="ending-${selectIndex}" name="ending">
        </div>
        <div class="col-md-3">
            <label for="depth-${selectIndex}" class="form-label">Depth</label>
            <input type="text" class="form-control" id="depth-${selectIndex}" name="depth">
        </div>
    </div>
</div>
    `;
}

function createFilterDataTemplate(selectIndex) {
    return `
       <div class="card p-3 mt-3" data-index="${selectIndex}">
    <h6 class="mb-3">Шаблон для filterData (select #${selectIndex})</h6>
    <div class="row gx-3 gy-2 align-items-center">
        <div class="col-md-3">
            <label for="trigger-${selectIndex}" class="form-label">Trigger value</label>
            <input type="text" class="form-control" id="trigger-${selectIndex}" name="trigger">
        </div>
        <div class="col-md-3">
            <label for="value-${selectIndex}" class="form-label">Value</label>
            <input type="text" class="form-control" id="value-${selectIndex}" name="value">
        </div>
        <div class="col-md-3">
            <label for="depth-${selectIndex}" class="form-label">Depth</label>
            <input type="text" class="form-control" id="depth-${selectIndex}" name="depth">
        </div>
    </div>
</div>
    `;
}

function createExtractHtmlItemsTemplate(selectIndex) {
    return `
       <div class="card p-3 mt-3" data-index="${selectIndex}">
            <h6 class="mb-3">Шаблон для parseData (select #${selectIndex})</h6>
            <div class="row gx-3 gy-2 align-items-center">
                <div class="col-md-4">
                    <label for="trigger-${selectIndex}" class="form-label">Trigger</label>
                    <input type="text" class="form-control" id="trigger-${selectIndex}" name="trigger">
                </div>
                <div class="col-md-4">
                    <label for="depth-${selectIndex}" class="form-label">Depth</label>
                    <input type="text" class="form-control" id="depth-${selectIndex}" name="depth">
                </div>
                <div class="col-md-4 d-flex align-items-ending">
                    <div class="w-100">
                        <label for="jsonB-${selectIndex}" class="form-label">jsonB</label>
                        <input type="text" class="form-control jsonB" id="jsonB-${selectIndex}" name="jsonb">
                    </div>
                    <button type="button" class="btn btn-info ms-2" id="expand-json-${selectIndex}">Развернуть</button>
                </div>
            </div>
                <div id="jsonB-container-${selectIndex}"></div>
        </div>
    `;
}

function createGenerateRequestsTemplate(selectIndex) {
    return `
       <div class="card p-3 mt-3" data-index="${selectIndex}">
            <h6 class="mb-3">Шаблон для GenerateNewRequests (select #${selectIndex})</h6>
            
            <div class="row gx-3 gy-2 align-items-center">
                <div class="col-md-2">
                    <label for="trigger-${selectIndex}" class="form-label">Trigger value</label>
                    <input type="text" class="form-control" id="trigger-${selectIndex}" name="trigger_value">
                </div>
                <div class="col-md-2">
                    <label for="depth-${selectIndex}" class="form-label">Depth</label>
                    <input type="text" class="form-control" id="depth-${selectIndex}" name="depth" value="0">
                </div>
                <div class="col-md-2">
                    <label for="quantity-${selectIndex}" class="form-label">Quantity</label>
                    <input type="text" class="form-control" id="quantity-${selectIndex}" name="quantity" value="0">
                </div>
                <div class="col-md-2">
                    <label for="request_process-${selectIndex}" class="form-label">Обработка запроса</label>
                    <input type="text" class="form-control" id="request_process-${selectIndex}" name="trigger_browser">
                </div>
                <div class="col-md-2">
                    <label for="trigger-url-${selectIndex}" class="form-label">Trigger url</label>
                    <input type="text" class="form-control" id="trigger-url-${selectIndex}" name="trigger_url">
                </div>
            </div>

            <div class="row gx-3 gy-2 align-items-center mt-2">
                <div class="col-md-6">
                    <label for="link_order-${selectIndex}" class="form-label">Link Order</label>
                    <input type="text" class="form-control" id="link_order-${selectIndex}" name="link_order">
                </div>
                <div class="col-md-6">
                    <label for="link_struct-${selectIndex}" class="form-label">Link Struct</label>
                    <input type="text" class="form-control" id="link_struct-${selectIndex}" name="link_struct">
                </div>
            </div>
       </div>
    `;
}

function createReturnValueTemplate(selectIndex) {
    return `
       <div class="card p-3 mt-3" data-index="${selectIndex}">
            <h6 class="mb-3">Шаблон для createReturnTemplate (select #${selectIndex})</h6>
            <div class="row gx-3 gy-2 align-items-center">
                <div class="col-md-2">
                    <label for="value-${selectIndex}" class="form-label">value</label>
                    <input type="text" class="form-control" id="value-${selectIndex}" name="value">
                </div>
                <div class="col-md-3">
                    <label for="depth-${selectIndex}" class="form-label">Depth</label>
                    <input type="text" class="form-control" id="depth-${selectIndex}" name="depth">
                </div>
            </div>
       </div>
    `;
}


// -----------  JSONB  -----------------

// Функция для создания формы JSON
function createJsonBForm(selectIndex) {
    return `
        <div class="block jsonB <!--d-none--> mt-3" id="jsonB-fields-${selectIndex}" data-index="${selectIndex}">
            <div class="mb-3">
                <label class="form-label">Type</label>
                <input type="text" class="form-control form-control-sm col-md-3" style="width: 25%;" id="type-${selectIndex}" name="type">
            </div>
            <div class="mb-3">
                <label class="form-label">Selector</label>
                <input type="text" class="form-control form-control-sm col-md-3" style="width: 25%;" id="selector-${selectIndex}" name="selector">
            </div>
            <div class="mb-3">
                <label class="form-label">Container</label>
                <input type="text" class="form-control form-control-sm col-md-3" style="width: 25%;" id="container-${selectIndex}" name="container">
            </div>
            <div class="mb-3">
                <label class="form-label">Items</label>
                <input type="text" class="form-control form-control-sm col-md-3" style="width: 25%;" id="items-${selectIndex}" name="items" placeholder="Заполнять через пробел">
            </div>

            <div class="mt-4 fields">
                <label class="form-label">Fields</label>
                <div class="row align-items-center field-row mt-3">
                    <div class="col-md-3">
                        <input type="text" class="form-control form-control-sm" name="field-name" placeholder="Field Name">
                    </div>
                    <div class="col-md-3">
                        <input type="text" class="form-control form-control-sm" name="field-value" placeholder="Field Value">
                    </div>
                    <div class="col-auto">
                        <button type="button" class="btn btn-success btn-sm add-field-btn">+</button>
                    </div>
                </div>
            </div>

            <div class="mt-4 attributes">
                <label class="form-label">Attributes</label>
                <div class="row align-items-center attr-row mt-3">
                    <div class="col-md-3">
                        <input type="text" class="form-control form-control-sm" name="attr-name" placeholder="Attr Name">
                    </div>
                    <div class="col-md-3">
                        <input type="text" class="form-control form-control-sm" name="attr-value" placeholder="Attr Value">
                    </div>
                    <div class="col-auto">
                        <button type="button" class="btn btn-success btn-sm add-attr-btn">+</button>
                    </div>
                </div>
            </div>

            <button type="button" class="btn btn-success mt-3 save-json-btn" data-index="${selectIndex}">✅</button>
        </div>
    `;
}

// Добавление строки Field
function addFieldRow(event) {
    const row = event.target.closest(".field-row");
    const parent = row.parentNode;

    const newRow = document.createElement("div");
    newRow.classList.add("row", "align-items-center", "field-row", "mt-3");
    newRow.innerHTML = `
        <div class="col-md-3">
            <input type="text" class="form-control form-control-sm" name="field-name" placeholder="Field Name">
        </div>
        <div class="col-md-3">
            <input type="text" class="form-control form-control-sm" name="field-value" placeholder="Field Value">
        </div>
        <div class="col-auto">
            <button type="button" class="btn btn-success btn-sm add-field-btn">+</button>
            <button type="button" class="btn btn-danger btn-sm remove-field-btn">-</button>
        </div>
    `;
    parent.appendChild(newRow);
}

// Удаление строки Field
function removeFieldRow(event) {
    const row = event.target.closest(".field-row");
    row.remove();
}

// Добавление строки Attribute
function addAttrRow(event) {
    const row = event.target.closest(".attr-row");
    const parent = row.parentNode;

    const newRow = document.createElement("div");
    newRow.classList.add("row", "align-items-center", "attr-row", "mt-3");
    newRow.innerHTML = `
        <div class="col-md-3">
            <input type="text" class="form-control form-control-sm" name="attr-name" placeholder="Attr Name">
        </div>
        <div class="col-md-3">
            <input type="text" class="form-control form-control-sm" name="attr-value" placeholder="Attr Value">
        </div>
        <div class="col-auto">
            <button type="button" class="btn btn-success btn-sm add-attr-btn">+</button>
            <button type="button" class="btn btn-danger btn-sm remove-attr-btn">-</button>
        </div>
    `;
    parent.appendChild(newRow);
}

// Удаление строки Attribute
function removeAttrRow(event) {
    const row = event.target.closest(".attr-row");
    row.remove();
}

// Функция для сохранения JSON данных
function saveJson(selectIndex) {
    const form = document.getElementById(`jsonB-fields-${selectIndex}`);
    if (!form) return;

    const type = form.querySelector(`#type-${selectIndex}`).value || "";
    const selector = form.querySelector(`#selector-${selectIndex}`).value || "";
    const container = form.querySelector(`#container-${selectIndex}`).value || "";
    const items = form.querySelector(`#items-${selectIndex}`).value.split(" ").filter(Boolean);

    const jsonData = {
        Type: type,
        Container: container,
        selector: selector,
        Items: items,
        Fields: collectFields(selectIndex),
        attributes: collectAttributes(selectIndex)
    };

    const jsonOutput = document.getElementById(`jsonB-${selectIndex}`);
    if (jsonOutput) {
        jsonOutput.value = JSON.stringify(jsonData, null, 2);
        jsonOutput.setAttribute("readonly", "true");
    }
}

// Функция для сбора данных из полей формы
function collectFields(selectIndex) {
    const form = document.getElementById(`jsonB-fields-${selectIndex}`);
    if (!form) return {};

    const fields = form.querySelectorAll('.fields input[name="field-name"]');
    const fieldValues = {};
    fields.forEach((field, index) => {
        const name = field.value;
        const value = form.querySelectorAll('.fields input[name="field-value"]')[index].value;
        if (name) fieldValues[name] = value;
    });
    return fieldValues;
}

// Функция для сбора атрибутов
function collectAttributes(selectIndex) {
    const form = document.getElementById(`jsonB-fields-${selectIndex}`);
    if (!form) return {};

    const attributes = form.querySelectorAll('.attributes input[name="attr-name"]');
    const attributeValues = {};
    attributes.forEach((attr, index) => {
        const name = attr.value;
        const value = form.querySelectorAll('.attributes input[name="attr-value"]')[index].value;
        if (name) attributeValues[name] = value;
    });
    return attributeValues;
}

// -----------  FORM  -----------------

// Сбор данных формы
function collectFormData() {
    let formData = {
        site: {
            id: parseInt(document.querySelector("input[name='id']").value) || 0,
            site_name: document.querySelector(".site-name").value,
            headless: document.querySelector("#headlessCheckbox").checked
        },
        request_period: [],
        site_requests: [],
        patterns: []
    };

    let siteNameId = formData.site.id;

    document.querySelectorAll(".block input[name='from']").forEach((fromInput, index) => {
        let toInput = document.querySelectorAll(".block input[name='to']")[index];
        formData.request_period.push({
            site_name_id: siteNameId,
            from: fromInput.value || 0,
            to: toInput.value || 0
        });
    });

    // site_requests
    document.querySelectorAll(".query-row").forEach((queryRow) => {
        const requestData = {
            site_name_id: siteNameId,
            name: queryRow.querySelector("input[name='name']").value || "не заполнено",
            value: queryRow.querySelector("input[name='value']").value || "не заполнено",
            depth: queryRow.querySelector("input[name='depth']").value || "0"
        };

        const idInput = queryRow.querySelector("input[name='id']").value;
        if (idInput) {
            requestData.id = parseInt(idInput);
        }

        formData.site_requests.push(requestData);
    });

    // pattern
    document.querySelectorAll(".pattern-block").forEach((patternBlock) => {
        let pattern = {
            site_name_id: siteNameId,
            name: patternBlock.querySelector("input[name='name']").value || "не заполнено",
            value: patternBlock.querySelector("input[name='value']").value || "не заполнено",
            depth: patternBlock.querySelector("input[name='depth']").value || "0",
            commands: {}
        };

        const idInput = patternBlock.querySelector("input[name='id']").value;
        if (idInput) {
            pattern.id = parseInt(idInput);
        }
        if (templateDataStorage.hasOwnProperty(pattern.name)) {
            pattern.commands = templateDataStorage[pattern.name];
        }
        formData.patterns.push(pattern);
    });

    console.log("collectFormData  templateDataStorage: ", templateDataStorage)

    return formData;
}

// Функция отправки данных на сервер
function sendFormData(formData) {

    console.log("sendFormData: ", formData);
    fetch("/api/settings/site", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(formData)
    })
        .then(async response => {
            const contentType = response.headers.get("Content-Type");

            if (!response.ok) {
                const errorText = await response.text();
                console.error("Ошибка сервера:", errorText);
                throw new Error(`HTTP ${response.status}: ${errorText}`);
            }

            if (contentType && contentType.includes("application/json")) {
                return response.json();
            } else {
                const text = await response.text();
                console.warn("Ответ не JSON:", text);
                return { message: text };
            }
        })
        .then(data => console.log("Ответ сервера:", data))
        .catch(error => console.error("Ошибка при отправке:", error));
}

// Функция обновления данных
function updateSite(formData) {
    console.log("updateSite: ", formData);
    let siteId = formData.site.id;

    fetch(`/api/settings/site/${siteId}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(formData)
    })
        .then(response => response.json())
        .then(responseData => {
            console.log("Ответ сервера:", responseData);
            showAlert(responseData.message, "success");
        })
        .catch(error => {
            console.error("Ошибка обновления:", error);
            showAlert("Ошибка обновления данных", "danger");
        });
}
