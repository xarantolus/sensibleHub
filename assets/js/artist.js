// The artist page has one switch that excludes every song by this artist from
// syncing, which is stored for the artist and not for each song.
function artistPage() {
    var container = document.querySelector(".artist-sync");
    if (!container) {
        return;
    }

    var artist = container.dataset.artist;
    var toggle = document.getElementById("artist-sync");
    var notif = document.getElementById("artist-sync-notif");

    toggle.addEventListener("change", function () {
        var sync = toggle.checked;
        // The request takes a moment, so the switch cannot be changed again during it
        toggle.disabled = true;

        ajax("/api/v2/artists/" + encodeURIComponent(artist) + "/sync", { sync: sync }).put(function (status, obj) {
            toggle.disabled = false;

            if (status === 204) {
                notif.innerText = sync ? "Songs by this artist are synced again" : "No song by this artist will be synced";
                return;
            }

            // The change did not happen, so the switch shows the old state again
            toggle.checked = !sync;
            notif.innerText = obj.detail || obj.title || obj.message || "Unknown error";
        })
    })
}
