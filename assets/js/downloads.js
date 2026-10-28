// The navbar shows what the downloader is doing: a badge with the number of
// downloads waiting, a panel with the link being fetched right now and a
// button that aborts it.
function initDownloadPanel() {
    var menu = document.getElementById("download-menu");
    if (!menu) {
        return;
    }

    var state = document.getElementById("download-state");
    var url = document.getElementById("download-url");
    var queued = document.getElementById("download-queued");
    var queuedText = document.getElementById("download-queued-text");
    var abort = document.getElementById("download-abort");

    function show(status) {
        var running = !!status.running;
        var waiting = status.queued || 0;

        queued.innerText = waiting;
        menu.style.display = running || waiting > 0 ? "" : "none";

        if (running) {
            state.innerText = "Downloading";
            url.innerText = status.url || "";
        } else {
            state.innerText = waiting > 0 ? "Waiting for the next download to start" : "Nothing downloading";
            url.innerText = "";
        }

        queuedText.innerText = waiting === 1 ? "1 download queued after this one" : waiting + " downloads queued after this one";
        abort.style.display = running ? "" : "none";
    }

    function refresh() {
        ajax("/api/v2/downloads").get(function (status, obj) {
            if (status === 200) {
                show(obj);
            }
        })
    }

    // events.js tells us when a download starts and ends, which is when the
    // panel changes most. Polling covers the queue shrinking in between them.
    window.downloadStatusChanged = refresh;

    refresh();
    setInterval(refresh, 5000);

    // The dropdown opens on hover, which mobile has no equivalent for, so the
    // badge has to open it by itself there.
    menu.querySelector(".navbar-link").addEventListener("click", function () {
        menu.classList.toggle("is-active");
    })

    abort.addEventListener("click", function () {
        if (!confirm("Are you sure you want to stop this download?")) {
            return;
        }

        ajax("/api/v2/downloads/current").del(function (status, obj) {
            if (status === 204) {
                refresh();
                return;
            }

            state.innerText = obj.detail || obj.title || obj.message || "Unknown error";
        })
    })
}

initDownloadPanel();
