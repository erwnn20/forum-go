const output = document.getElementById('topic-list');
const socketTopic = new WebSocket('ws://localhost:8080/echo/topic');
const form = document.getElementById('topicCreation')

socketTopic.onopen = function () {
    socketTopic.send(JSON.stringify({
        method: 'get',
    }));
};

socketTopic.onmessage = function (e) {
    const data = JSON.parse(e.data)
    if (data.list) {
        output.innerHTML = '';
        setTopics(data.list);
    }
    if (data.topic) {
        const index = document.querySelectorAll('#topic-list li').length
        createTopic(data.topic, index)
    }
};

function setTopics(topicList) {
    if (topicList != null) topicList.forEach(createTopic);
    else console.error('topicList not found');
}

function createTopic(topicData, index) {
    output.innerHTML += `<li>
                            <div class="categorySubDiv">
                                <svg class="chatIcon" fill="#000000" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 60 60">
                                    <g>
                                        <path
                                            d="M26,9.586C11.664,9.586,0,20.09,0,33c0,4.499,1.418,8.856,4.106,12.627c-0.51,5.578-1.86,9.712-3.813,11.666c-0.304,0.304-0.38,0.768-0.188,1.153C0.276,58.789,0.625,59,1,59c0.046,0,0.093-0.003,0.14-0.01c0.349-0.049,8.432-1.213,14.317-4.585c3.33,1.333,6.874,2.009,10.544,2.009c14.336,0,26-10.503,26-23.414S40.337,9.586,26,9.586z" />
                                        <path
                                            d="M55.894,37.042C58.582,33.27,60,28.912,60,24.414C60,11.503,48.337,1,34,1c-8.246,0-15.968,3.592-20.824,9.42C17.021,8.614,21.38,7.586,26,7.586c15.439,0,28,11.4,28,25.414c0,5.506-1.945,10.604-5.236,14.77c4.946,1.887,9.853,2.6,10.096,2.634c0.047,0.006,0.094,0.01,0.14,0.01c0.375,0,0.724-0.211,0.895-0.554c0.192-0.385,0.116-0.849-0.188-1.153C57.753,46.753,56.403,42.619,55.894,37.042z" />
                                    </g>
                                </svg>
                                <div class="subject">
                                    <h4><a href="/topic/${topicData.ID}">${topicData.Title}</a></h4>
                                </div>
                            </div>
                            <div class="topic-stats">
                                <div class="topic-stats-sub">
                                    <p>${topicData.Size} messages</p>
                                    <p> - </p>
                                    <p>${topicData.ParticipantSize} paticipants</p>
                                </div>
                                <div class="topic-stats-sub">
                                ${topicData.LastPost.Title ? `<p>Last post : </p>
                                                        <p class="last-post-title">${topicData.LastPost.Title}</p>
                                                        <p>by ${topicData.LastPost.User.Name}</p>` : ""}
                                </div>
                            </div>
                        </li>`
}

function sendNewTopic() {
    const title = document.getElementById('topic-title');
    socketTopic.send(JSON.stringify({
        method: 'post',
        title: title.value,
    }));
    cancelNewTopic();
}

function openNewTopic(button) {
    button.classList.add('hide')
    form.classList.remove('hide')
    document.getElementById('headerButtons').style.alignSelf = 'center';
}

function cancelNewTopic() {
    const button = document.getElementById('new-topic-btn')
    button.classList.remove('hide')
    document.getElementById('headerButtons').style.alignSelf = 'auto';

    form.reset();
    form.classList.add('hide')
}