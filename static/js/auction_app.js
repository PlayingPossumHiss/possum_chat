// Страница аукциона донатов: варианты (слева) и входящие донаты (справа).
// Суммы на сервере хранятся в копейках, на странице — в рублях с копейками.

document.addEventListener("DOMContentLoaded", function() {
    createApp();
})

const API = "/api/v1/auction";
const INCOMING_REFRESH_MS = 200;
const TIMER_TICK_MS = 200;
const ERROR_HIDE_MS = 4000;
const KOPECKS_IN_RUBLE = 100;
const FRACTION_DIGITS = 2;
const MS_IN_SECOND = 1000;
const SECONDS_IN_MINUTE = 60;
const SECONDS_IN_HOUR = 3600;
const HMS_PARTS = 3;
const HMS_PAD = 2;

function createApp() {
    // Момент (Date.now()) окончания отсчёта; отсчёт пересчитывается от него на каждом тике,
    // чтобы не «уплывать» при троттлинге таймеров в фоновой вкладке.
    let timerEndsAt = 0;

    const app = new Vue({
        el: '#app',
        data: {
            variants: [],
            incoming: [],
            newName: "",
            newSum: "",
            error: "",
            draggedId: null,
            dragOver: 0,
            timerRunning: false,
            timerRemainingSec: 0,
            timerInput: "00:00:00",
        },
        computed: {
            timerDisplay: function() {
                return formatHMS(this.timerRemainingSec);
            },
        },
        methods: {
            formatSum: formatSum,

            startTimer: function() {
                if (app.timerRemainingSec <= 0) {
                    showError("Установите время таймера");
                    return;
                }

                timerEndsAt = Date.now() + app.timerRemainingSec * MS_IN_SECOND;
                app.timerRunning = true;
            },

            stopTimer: function() {
                app.timerRemainingSec = remainingSec(timerEndsAt);
                app.timerRunning = false;
                app.timerInput = formatHMS(app.timerRemainingSec);
            },

            addMinutes: function(minutes) {
                const deltaSec = minutes * SECONDS_IN_MINUTE;
                if (app.timerRunning) {
                    timerEndsAt += deltaSec * MS_IN_SECOND;
                    return;
                }

                app.timerRemainingSec += deltaSec;
                app.timerInput = formatHMS(app.timerRemainingSec);
            },

            onTimerInput: function() {
                const parsed = parseHMS(app.timerInput);
                if (parsed !== null) {
                    app.timerRemainingSec = parsed;
                }
            },

            applyName: function(variant) {
                const name = variant.nameInput.trim();
                if (name === "") {
                    showError("Название не может быть пустым");
                    variant.nameInput = variant.name;
                    return;
                }

                if (name === variant.name) {
                    variant.nameInput = variant.name;
                    return;
                }

                callApi(API + "/variant/" + variant.id + "/rename", "POST", {name: name}, function() {
                    variant.name = name;
                    variant.nameInput = name;
                }, function(xhr) {
                    variant.nameInput = variant.name;
                    onError(xhr);
                });
            },

            applySum: function(variant) {
                const newKopecks = parseSum(variant.sumInput);
                if (newKopecks === null) {
                    showError("Некорректная сумма: \"" + variant.sumInput + "\"");
                    variant.sumInput = toInput(variant.sum);
                    return;
                }

                const delta = newKopecks - variant.sum;
                if (delta === 0) {
                    variant.sumInput = toInput(variant.sum);
                    return;
                }

                addToVariant(variant, delta);
            },

            applyDelta: function(variant) {
                const delta = parseSum(variant.delta);
                if (delta === null) {
                    showError("Некорректная сумма: \"" + variant.delta + "\"");
                    return;
                }

                variant.delta = "";
                addToVariant(variant, delta);
            },

            addVariant: function() {
                const name = app.newName.trim();
                const sum = parseSum(app.newSum);
                if (name === "") {
                    showError("Название не может быть пустым");
                    return;
                }
                if (sum === null) {
                    showError("Некорректная сумма: \"" + app.newSum + "\"");
                    return;
                }

                callApi(API + "/variant", "POST", {name: name, sum: sum}, function() {
                    app.newName = "";
                    app.newSum = "";
                    refreshVariants();
                }, onError);
            },

            removeVariant: function(id) {
                if (!confirm("Удалить вариант #" + id + "?")) {
                    return;
                }

                callApi(API + "/variant/" + id, "DELETE", null, refreshVariants, onError);
            },

            acceptIncoming: function(id) {
                callApi(API + "/incoming_to_variant", "POST", {incoming_id: id, to_variant: 0}, function() {
                    refreshVariants();
                    refreshIncoming();
                }, onError);
            },

            rejectIncoming: function(id) {
                callApi(API + "/incoming_variant/" + id, "DELETE", null, refreshIncoming, onError);
            },

            onDragStart: function(id) {
                app.draggedId = id;
            },

            onDragEnd: function() {
                app.draggedId = null;
                app.dragOver = 0;
            },

            onDragOver: function(variantId) {
                app.dragOver = variantId;
            },

            onDragLeave: function(variantId) {
                if (app.dragOver === variantId) {
                    app.dragOver = 0;
                }
            },

            onDrop: function(variantId) {
                app.dragOver = 0;
                if (app.draggedId === null) {
                    return;
                }

                const incomingId = app.draggedId;
                app.draggedId = null;
                callApi(API + "/incoming_to_variant", "POST", {incoming_id: incomingId, to_variant: variantId}, function() {
                    refreshVariants();
                    refreshIncoming();
                }, onError);
            },
        },
    });

    // addToVariant прибавляет delta копеек к варианту (delta < 0 — уменьшение).
    // Сервер не даёт сумме уйти ниже нуля и возвращает новую сумму; строка обновляется на месте.
    function addToVariant(variant, delta) {
        if (delta === 0) {
            return;
        }

        callApi(API + "/variant/" + variant.id + "/add_sum", "POST", {delta: delta}, function(xhr) {
            variant.sum = xhr.response.sum;
            variant.sumInput = toInput(variant.sum);
            sortVariants();
        }, function(xhr) {
            variant.sumInput = toInput(variant.sum);
            onError(xhr);
        });
    }

    function refreshVariants() {
        callApi(API + "/variants", "GET", null, function(xhr) {
            app.variants = xhr.response.map(function(variant) {
                return {
                    id: variant.id,
                    name: variant.name,
                    nameInput: variant.name,
                    sum: variant.sum,
                    sumInput: toInput(variant.sum),
                    delta: "",
                };
            });
            sortVariants();
        }, onError);
    }

    // sortVariants упорядочивает варианты по сумме по убыванию; при равной сумме — по id по возрастанию.
    // Строки привязаны через :key="id", поэтому Vue перемещает существующие элементы,
    // и несохранённые черновики в полях других строк не теряются.
    function sortVariants() {
        app.variants.sort(function(a, b) {
            return b.sum - a.sum || a.id - b.id;
        });
    }

    function refreshIncoming() {
        callApi(API + "/incoming_variants", "GET", null, function(xhr) {
            app.incoming = xhr.response;
        }, onError);
    }

    function onError(xhr) {
        const message = xhr.response && xhr.response.message ? xhr.response.message : xhr.status;
        showError(message);
    }

    let errorTimer = null;

    function showError(message) {
        app.error = message;
        clearTimeout(errorTimer);
        errorTimer = setTimeout(function() { app.error = ""; }, ERROR_HIDE_MS);
    }

    // toInput — копейки в строку для поля ввода: 50000 -> "500.00".
    function toInput(kopecks) {
        const match = /^(\d+\.\d{2})/.exec(formatSum(kopecks));
        return match[1];
    }

    // formatSum — копейки в "500.00 ₽".
    function formatSum(kopecks) {
        const rubles = Math.floor(kopecks / KOPECKS_IN_RUBLE);
        const kopeckPart = String(kopecks % KOPECKS_IN_RUBLE).padStart(FRACTION_DIGITS, "0");
        return rubles + "." + kopeckPart + " ₽";
    }

    // parseSum — "123.45", "123,45" или "123" в копейки; null если некорректно.
    // Пробелы и знак рубля игнорируются.
    function parseSum(value) {
        const match = /^(\d+)(?:[.,](\d{1,2}))?$/.exec(String(value).replace(/[₽\s]/g, ""));
        if (match === null) {
            return null;
        }

        const fraction = (match[2] || "").padEnd(FRACTION_DIGITS, "0");
        return Number(match[1]) * KOPECKS_IN_RUBLE + Number(fraction);
    }

    refreshVariants();
    refreshIncoming();
    setInterval(refreshIncoming, INCOMING_REFRESH_MS);
    setInterval(tickTimer, TIMER_TICK_MS);

    // tickTimer — пересчитывает остаток от момента окончания; на нуле останавливает.
    function tickTimer() {
        if (!app.timerRunning) {
            return;
        }

        app.timerRemainingSec = remainingSec(timerEndsAt);
        if (app.timerRemainingSec <= 0) {
            app.timerRemainingSec = 0;
            app.timerRunning = false;
            app.timerInput = "00:00:00";
        }
    }

    // remainingSec — сколько целых секунд осталось до endsAt (округление вверх, чтобы отсчёт начинался с полного значения).
    function remainingSec(endsAt) {
        return Math.ceil((endsAt - Date.now()) / MS_IN_SECOND);
    }

    // formatHMS — секунды в "ЧЧ:ММ:СС".
    function formatHMS(totalSec) {
        const hours = Math.floor(totalSec / SECONDS_IN_HOUR);
        const minutes = Math.floor((totalSec % SECONDS_IN_HOUR) / SECONDS_IN_MINUTE);
        const seconds = totalSec % SECONDS_IN_MINUTE;
        return [hours, minutes, seconds].map(function(part) {
            return String(part).padStart(HMS_PAD, "0");
        }).join(":");
    }

    // parseHMS — "ЧЧ:ММ:СС" (или "ЧЧ:ММ") в секунды; null если некорректно.
    function parseHMS(value) {
        const parts = String(value).split(":");
        if (parts.length < HMS_PARTS - 1 || parts.length > HMS_PARTS) {
            return null;
        }

        while (parts.length < HMS_PARTS) {
            parts.push("0");
        }

        const [hours, minutes, seconds] = parts.map(Number);
        if ([hours, minutes, seconds].some(isNaN)) {
            return null;
        }

        return hours * SECONDS_IN_HOUR + minutes * SECONDS_IN_MINUTE + seconds;
    }
}
