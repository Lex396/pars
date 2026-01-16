
// Функция для уведомлений
function showAlert(message, type) {
    let alertBox = document.getElementById("alertBox");
    let alertMessage = document.getElementById("alertMessage");

    alertMessage.textContent = message;
    alertBox.className = `alert alert-${type}`;
    alertBox.classList.remove("d-none");

    setTimeout(() => alertBox.classList.add("d-none"), 5000);
}








































