const socketReaction = new WebSocket("ws://localhost:8080/echo/reaction");

socketReaction.onmessage = function (e) {
    const data = JSON.parse(e.data);
    if (data.list) {
        setCheckedLike(data.list)
    } else if (data.index != null) {
        const postScore = document.querySelectorAll('.post-score')[data.index];
        postScore.innerText = data.postLike;
    }
};

async function getReactions() {
    await waitForSocketConnection(socketReaction)
    socketReaction.send(JSON.stringify({
        method: 'get',
        topicID: getTopicId(window.location.pathname),
    }));
}

function sendLike(index) {
    const postID = parseInt(document.querySelectorAll('.post')[index].getAttribute('data-ID'))
    const form = document.querySelectorAll('.postRating')[index];
    const selectedRadio = form.querySelector('input[type="radio"]:checked');

    socketReaction.send(JSON.stringify({
        method: 'post',
        index: index,
        postID: postID,
        value: selectedRadio ? selectedRadio.value : "null"
    }));
}

function updateRatio() {
    document.querySelectorAll('.postRating').forEach((form, index) => {
        const radios = form.querySelectorAll('input[type="radio"]');
        let selectedRadio = null;

        radios.forEach(radio => {
            radio.addEventListener('click', function () {
                if (selectedRadio === this) {
                    selectedRadio.checked = false;
                    selectedRadio = null;
                } else selectedRadio = this;
                sendLike(index)
            });
        });
    });
}

function setCheckedLike(data) {
    const likeValues = {
        '1': 'like',
        '-1': 'dislike'
    };
    const likeForms = document.querySelectorAll('.postRating');
    likeForms.forEach((likeForm, index) => {
        const postID = parseInt(document.querySelectorAll('.post')[index].getAttribute('data-ID'))

        let likeValue
        if (data[postID]) likeValue = likeValues[data[postID].Like];
        if (likeValue)  likeForm.querySelector(`input[name="like-${index}"][value="${likeValue}"]`).checked = true;
    });
}

function waitForSocketConnection(socket) {
    return new Promise((resolve, reject) => {
        const maxRetries = 10;
        let retries = 0;

        const checkConnection = () => {
            if (socket.readyState === WebSocket.OPEN) {
                resolve();
            } else if (retries < maxRetries) {
                retries++;
                setTimeout(checkConnection, 50); // Check again in 100ms
            } else {
                reject(new Error("Failed to connect to WebSocket."));
            }
        };

        checkConnection();
    });
}
