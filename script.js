
async function nextEpisode(id) {
    const response = await fetch(`/update?id=${id}`, {
        method: "POST"
    });

    if (response.ok) {
        location.reload();
    }
}

async function prevEpisode(id) {
    await fetch(`/reduce?id=${id}`, { method: "POST" })
    location.reload()
}