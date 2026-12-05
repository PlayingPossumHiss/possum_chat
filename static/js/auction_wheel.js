// Страница «Колесо аукциона»: список вариантов с шансами, колесо и управление.
// Шансы считаются здесь же (calculateChances) по тем же формулам, что и в сервисе
// (internal/service/auction/variants_scale.go), поэтому сектора колеса совпадают с реальным розыгрышем.
// Если формулы в сервисе изменятся — их нужно синхронно поправить и здесь.

document.addEventListener("DOMContentLoaded", function() {
    createApp();
})

const API = "/api/v1/auction";
const REFRESH_MS = 500;
const ERROR_HIDE_MS = 4000;
const DEFAULT_SECONDS = 5;
const MIN_SECONDS = 1;
const MAX_SECONDS = 60;
const FULL_TURNS = 5;
const JITTER = 0.4;
const LABEL_MIN_CHANCE = 0.05;
const LABEL_MAX_LEN = 12;
const DEGREES_IN_CIRCLE = 360;
const RADIUS = 100;
const LABEL_START_RADIUS = 30;
const KOPECKS_IN_RUBLE = 100;
const PERCENT = 100;
const MODE_SIMPLE = "simple";
const MODE_KNOCKOUT = "knockout";
const PALETTE = [
    "#0d6efd", "#dc3545", "#198754", "#fd7e14", "#6f42c1", "#20c997",
    "#d63384", "#0dcaf0", "#6610f2", "#c99a00", "#6c757d", "#212529",
];

function createApp() {
    let revealTimer = null;

    const app = new Vue({
        el: '#app',
        data: {
            variants: [],
            sectors: [],
            mode: MODE_SIMPLE,
            seconds: DEFAULT_SECONDS,
            rotation: 0,
            spinning: false,
            spinDuration: 0,
            result: "",
            highlightedId: 0,
            error: "",
        },
        computed: {
            canSpin: function() {
                return !this.spinning && this.sectors.length > 0;
            },

            rotorStyle: function() {
                return {
                    transform: "rotate(" + this.rotation + "deg)",
                    transition: this.spinning
                        ? "transform " + this.spinDuration + "s cubic-bezier(0.15, 0.7, 0.1, 1)"
                        : "none",
                };
            },
        },
        methods: {
            formatSum: formatSum,
            formatChance: formatChance,

            modeClass: function(mode) {
                return this.mode === mode ? "btn-primary" : "btn-outline-primary";
            },

            // setMode переключает режим; если уже есть выбывшие — сначала сбрасываем их,
            // чтобы розыгрыш шёл только по не выбывшим вариантам.
            setMode: function(mode) {
                if (this.mode === mode || this.spinning) {
                    return;
                }

                this.mode = mode;
                this.result = "";
                this.highlightedId = 0;

                if (this.variants.some(function(v) { return v.isOut; })) {
                    callApi(API + "/reset_outs", "POST", null, refresh, onError);
                    return;
                }

                refresh();
            },

            spin: function() {
                if (!this.canSpin) {
                    return;
                }

                const duration = clampSeconds(app.seconds);
                const snapshot = app.sectors.slice();
                const endpoint = app.mode === MODE_KNOCKOUT ? "/out_one_variant" : "/choose_winner";

                app.result = "";
                app.highlightedId = 0;
                app.spinning = true;
                app.spinDuration = duration;

                callApi(API + endpoint, "POST", null, function(xhr) {
                    const id = xhr.response.id;
                    const sector = snapshot.find(function(s) { return s.id === id; });
                    if (!sector) {
                        app.spinning = false;
                        showError("Сервер выбрал вариант, которого нет на колесе");
                        return;
                    }

                    // Имя берём из snapshot: после reveal выбывший исчезнет из списка.
                    const name = sector.name;
                    rotateTo(sector, function() {
                        app.result = name;
                        app.highlightedId = id;
                        refresh();
                    });
                }, function(xhr) {
                    app.spinning = false;
                    onError(xhr);
                });
            },

            reset: function() {
                if (this.spinning) {
                    return;
                }

                this.result = "";
                this.highlightedId = 0;
                callApi(API + "/reset_outs", "POST", null, refresh, onError);
            },
        },
    });

    function clampSeconds(value) {
        const parsed = parseInt(value, 10);
        if (isNaN(parsed)) {
            return DEFAULT_SECONDS;
        }

        return Math.min(MAX_SECONDS, Math.max(MIN_SECONDS, parsed));
    }

    // rotateTo докручивает колесо так, чтобы сектор оказался под стрелкой (вверху),
    // и по истечении анимации вызывает done. Случайное смещение внутри сектора — чтобы не вставать ровно в центр.
    function rotateTo(sector, done) {
        const halfWidth = (sector.end - sector.start) / 2;
        const target = (sector.start + sector.end) / 2 + (Math.random() * 2 - 1) * JITTER * halfWidth;

        const current = ((app.rotation % DEGREES_IN_CIRCLE) + DEGREES_IN_CIRCLE) % DEGREES_IN_CIRCLE;
        const delta = ((-target - current) % DEGREES_IN_CIRCLE + DEGREES_IN_CIRCLE) % DEGREES_IN_CIRCLE;

        // Меняем угол следующим тиком: к этому моменту на роторе уже применён transition.
        Vue.nextTick(function() {
            app.rotation += FULL_TURNS * DEGREES_IN_CIRCLE + delta;
        });

        clearTimeout(revealTimer);
        revealTimer = setTimeout(function() {
            app.spinning = false;
            app.rotation = ((app.rotation % DEGREES_IN_CIRCLE) + DEGREES_IN_CIRCLE) % DEGREES_IN_CIRCLE;
            done();
        }, app.spinDuration * 1000);
    }

    // refresh загружает варианты и шансы и пересобирает сектора. Во время вращения пропускается,
    // чтобы выбывший не зачеркнулся раньше, чем колесо остановится.
    function refresh() {
        if (app.spinning) {
            return;
        }

        callApi(API + "/variants", "GET", null, function(xhr) {
            const chances = calculateChances(xhr.response, app.mode);

            app.variants = xhr.response.map(function(v) {
                return {
                    id: v.id,
                    name: v.name,
                    sum: v.sum,
                    isOut: v.is_out,
                    chance: chances[v.id] || 0,
                    color: PALETTE[v.id % PALETTE.length],
                };
            });

            app.sectors = buildSectors(app.variants);
        }, onError);
    }

    // calculateChances повторяет формулы сервиса (internal/service/auction/variants_scale.go),
    // чтобы сектора колеса совпадали с реальным розыгрышем ChooseWinner / OutOneVariant.
    // В сумме шансы равны 1; варианты с нулевой суммой не участвуют.
    // Обрати внимание: в «Простом» режиме сервис не исключает выбывших — здесь то же самое.
    function calculateChances(variants, mode) {
        const inPlay = variants.filter(function(v) {
            return v.sum > 0 && (mode === MODE_SIMPLE || !v.is_out);
        });
        const total = inPlay.reduce(function(acc, v) { return acc + v.sum; }, 0);
        const chances = {};

        if (total === 0) {
            return chances;
        }

        // Единственный участник в режиме выбывания: деление на (n - 1) не определено, шанс — 100 %.
        if (mode === MODE_KNOCKOUT && inPlay.length === 1) {
            chances[inPlay[0].id] = 1;
            return chances;
        }

        inPlay.forEach(function(v) {
            const share = v.sum / total;
            chances[v.id] = mode === MODE_KNOCKOUT ? (1 - share) / (inPlay.length - 1) : share;
        });

        return chances;
    }

    // buildSectors строит сектора не выбывших вариантов с ненулевым шансом, по возрастанию id,
    // начиная с 12 часов по часовой стрелке.
    function buildSectors(variants) {
        const active = variants.filter(function(v) { return v.chance > 0; });
        const sectors = [];
        let start = 0;

        active.forEach(function(v) {
            const end = start + v.chance * DEGREES_IN_CIRCLE;
            const single = active.length === 1;
            const sector = {
                id: v.id,
                name: v.name,
                chance: v.chance,
                color: v.color,
                start: start,
                end: single ? DEGREES_IN_CIRCLE : end,
                full: single,
                path: single ? "" : sectorPath(start, end),
            };

            if (v.chance > LABEL_MIN_CHANCE) {
                const mid = midAngle(start, end);
                const flipped = mid > 180;
                sector.label = v.name.length > LABEL_MAX_LEN ? v.name.slice(0, LABEL_MAX_LEN) + "…" : v.name;
                // Подпись вдоль радиуса; на левой половине разворачиваем, чтобы не читать вверх ногами.
                sector.labelTransform = "rotate(" + (mid - 90 + (flipped ? 180 : 0)) + ")";
                sector.labelX = flipped ? -LABEL_START_RADIUS : LABEL_START_RADIUS;
                sector.labelAnchor = flipped ? "end" : "start";
            }

            sectors.push(sector);
            start = end;
        });

        return sectors;
    }

    function midAngle(start, end) {
        return (start + end) / 2;
    }

    // sectorPath — дуга от start до end (градусы по часовой от 12 часов).
    function sectorPath(start, end) {
        const p0 = polar(start);
        const p1 = polar(end);
        const largeArc = end - start > 180 ? 1 : 0;
        return "M0,0 L" + p0.x + "," + p0.y + " A" + RADIUS + "," + RADIUS + " 0 " + largeArc + " 1 " + p1.x + "," + p1.y + " Z";
    }

    // polar — угол (по часовой от 12 часов) в точку окружности.
    function polar(angle) {
        const rad = angle * Math.PI / 180;
        return {x: (RADIUS * Math.sin(rad)).toFixed(3), y: (-RADIUS * Math.cos(rad)).toFixed(3)};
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

    // formatSum — копейки в "500.00 ₽".
    function formatSum(kopecks) {
        const rubles = Math.floor(kopecks / KOPECKS_IN_RUBLE);
        const kopeckPart = String(kopecks % KOPECKS_IN_RUBLE).padStart(2, "0");
        return rubles + "." + kopeckPart + " ₽";
    }

    // formatChance — доля 0..1 в проценты; "<1%" для ненулевых мелких.
    function formatChance(chance) {
        if (chance > 0 && Math.round(chance * PERCENT) === 0) {
            return "<1%";
        }

        return Math.round(chance * PERCENT) + "%";
    }

    // onSpace — пробел запускает «Вращать» (та же проверка canSpin, что и у кнопки).
    // Не срабатывает, когда фокус в поле ввода (там пробел — это ввод) или на кнопке, выбранной
    // клавиатурой (:focus-visible — Tab): там пробел «нажимает» саму кнопку, и был бы двойной запуск.
    // Кнопка, на которую просто кликнули мышью (например, переключатель режима), focus-visible не даёт —
    // иначе после клика по «На выбывание» пробел переставал крутить.
    // event.repeat игнорируется, чтобы зажатый пробел не запускал колесо повторно.
    function onSpace(event) {
        if (event.code !== "Space" || event.repeat) {
            return;
        }

        const tag = (document.activeElement && document.activeElement.tagName || "").toLowerCase();
        if (["input", "textarea", "select", "optgroup", "option"].indexOf(tag) !== -1) {
            return;
        }

        if (tag === "button" && isKeyboardFocused(document.activeElement)) {
            return;
        }

        event.preventDefault();
        app.spin();
    }

    function isKeyboardFocused(element) {
        try {
            return element.matches(":focus-visible");
        } catch (e) {
            // Старый браузер без :focus-visible — считаем, что фокус клавиатурный (безопаснее).
            return true;
        }
    }

    refresh();
    setInterval(refresh, REFRESH_MS);
    document.addEventListener("keydown", onSpace);
}
