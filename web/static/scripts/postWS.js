const output = document.getElementById('commentSection');
const socketPosts = new WebSocket('ws://localhost:8080/echo/post');
let imgPost64 = '';

const userSvg = `<svg class="userIcon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256">
            <g style="stroke: none; stroke-width: 0; stroke-dasharray: none; stroke-linecap: butt; stroke-linejoin: miter; stroke-miterlimit: 10; fill: none; fill-rule: nonzero; opacity: 1;"
               transform="translate(1.4065934065934016 1.4065934065934016) scale(2.81 2.81)">
                <path d="M 45 90 C 20.187 90 0 69.813 0 45 C 0 20.187 20.187 0 45 0 c 24.813 0 45 20.187 45 45 C 90 69.813 69.813 90 45 90 z M 45 2 C 21.29 2 2 21.29 2 45 c 0 23.71 19.29 43 43 43 c 23.71 0 43 -19.29 43 -43 C 88 21.29 68.71 2 45 2 z"
                      style="stroke: none; stroke-width: 1; stroke-dasharray: none; stroke-linecap: butt; stroke-linejoin: miter; stroke-miterlimit: 10; fill: rgb(0,0,0); fill-rule: nonzero; opacity: 1;"
                      transform=" matrix(1 0 0 1 0 0) " stroke-linecap="round"/>
                <path d="M 45 51.117 c -8.632 0 -15.655 -7.023 -15.655 -15.655 S 36.368 19.808 45 19.808 s 15.654 7.023 15.654 15.655 S 53.632 51.117 45 51.117 z M 45 21.808 c -7.529 0 -13.655 6.125 -13.655 13.655 S 37.471 49.117 45 49.117 s 13.654 -6.125 13.654 -13.655 S 52.529 21.808 45 21.808 z"
                      style="stroke: none; stroke-width: 1; stroke-dasharray: none; stroke-linecap: butt; stroke-linejoin: miter; stroke-miterlimit: 10; fill: rgb(0,0,0); fill-rule: nonzero; opacity: 1;"
                      transform=" matrix(1 0 0 1 0 0) " stroke-linecap="round"/>
                <path d="M 45 90 c -7.53 0 -14.986 -1.9 -21.56 -5.495 l -0.521 -0.284 V 71.197 c 0 -12.175 9.905 -22.08 22.081 -22.08 c 12.176 0 22.081 9.905 22.081 22.08 v 13.023 l -0.521 0.284 C 59.985 88.1 52.53 90 45 90 z M 24.919 83.03 C 31.072 86.283 38.002 88 45 88 s 13.928 -1.717 20.081 -4.97 V 71.197 c 0 -11.072 -9.009 -20.08 -20.081 -20.08 s -20.081 9.008 -20.081 20.08 V 83.03 z"
                      style="stroke: none; stroke-width: 1; stroke-dasharray: none; stroke-linecap: butt; stroke-linejoin: miter; stroke-miterlimit: 10; fill: rgb(0,0,0); fill-rule: nonzero; opacity: 1;"
                      transform=" matrix(1 0 0 1 0 0) " stroke-linecap="round"/>
            </g>
        </svg>`

socketPosts.onopen = function () {
    allPost();
};

socketPosts.onmessage = async function (e) {
    const data = JSON.parse(e.data)
    document.getElementById('post-error').classList.add('hide');
    document.getElementById('filter-error').classList.add('hide');

    if (data.topic)
        document.getElementById('topic-title').innerText = data.topic.Title
    if (data.list || data.list === null) {
        output.innerHTML = '';
        await setPosts(data.list ? data.list : [], data.userID !== -1);
    }
    if (data.post) {
        const index = document.querySelectorAll('.post').length;
        createPost(data.post, index, data.userID !== -1);
    }
    if (data.err) {
        switch (data.err) {
            case "post":
                document.getElementById('post-error').classList.remove('hide');
                break;
            case "filter":
                document.getElementById('filter-error').classList.remove('hide');
                break;
            default:
                window.location.pathname = "/";
        }
    }
};

async function setPosts(postList, user) {
    if (postList != null) {
        postList.forEach((postData, index) => {
            createPost(postData, index, user)
        })
        await getReactions()
    } else console.error('postList not found');
}

function createPost(postData, index, user) {
    const post = document.createElement('div');
    post.classList.add('post');
    post.setAttribute('data-ID', `${postData.ID}`)

    const userInfos = document.createElement('div');
    userInfos.classList.add('user');
    userInfos.innerHTML += `<h3>${postData.User.Name}</h3>`;
    userInfos.innerHTML += userSvg;
    userInfos.innerHTML += `<p>rang</p>`;
    post.appendChild(userInfos);

    const messageInfos = document.createElement('div');
    messageInfos.classList.add('message');
    const date = new Date(postData.Date);
    const formattedDate = new Intl.DateTimeFormat('en-US',  {
        year: "numeric",
        month: "numeric",
        day: "numeric",
        hour: "numeric",
        minute: "numeric",
        hour12: false,
    }).format(date)
    messageInfos.innerHTML += `<div class='post-title'><h4>${postData.Title}</h4><p>posted on ${formattedDate}</p></div>`;
    messageInfos.innerHTML += `<div>`
    if (postData.TextContent) {
        const messageText = document.createElement('p');
        messageText.textContent = postData.TextContent;
        messageInfos.appendChild(messageText);
    }
    if (postData.ImgContent)
        messageInfos.innerHTML += `<img src="/static/img/${postData.ImgContent}" alt="post image"/>`
    messageInfos.innerHTML += `</div>`

    messageInfos.innerHTML += `<form class="postRating">
                                    <p class="postScore">rating : <span class="post-score">${postData.LikeRatio}</span></p>
                                    <label>
                                        <input type="radio" name="like-${index}" value="like" ${!user ? "disabled" : ""}>👍
                                    </label>
                                    <label>
                                        <input type="radio" name="like-${index}" value="dislike" ${!user ? "disabled" : ""}>👎
                                    </label>
                                </form>`;

    const commentContainer = document.createElement('div');
    commentContainer.classList.add('comment-container');

    const commentButtons = document.createElement('div');
    commentButtons.classList.add('comment-buttons', 'double-buttons');
    commentButtons.innerHTML += `<button class="show-comment-button button" onclick="showComments(${index})">
                                        <p>Comments (${(postData.Comments) ? postData.Comments.length : 0})</p>
                                        <svg class="arrow" xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="white" viewBox="0 0 16 16">
                                            <path d="m12.14 8.753-5.482 4.796c-.646.566-1.658.106-1.658-.753V3.204a1 1 0 0 1 1.659-.753l5.48 4.796a1 1 0 0 1 0 1.506z"/>
                                          </svg>
                                    </button>`
    commentButtons.innerHTML += `<button class="new-comment-button button" type="button" onclick="newComment(${index})" ${!user ? "disabled" : ""}>New Commentary</button>`;
    commentContainer.appendChild(commentButtons);

    const commentContent = document.createElement('div');
    commentContent.classList.add('comments-content', 'hide');
    commentContainer.appendChild(commentContent);

    commentContainer.innerHTML += `<form class="new-comment-form hide" onsubmit="sendComment(${index})" method="post">
                                                <div>
                                                    <label for="commentImage-${index}" tabindex="0" class="customFileUpload">upload file</label>
                                                    <input type="file" id="commentImage-${index}" class="commentImage" onchange="imgCommentUpdate(${index})" accept="image/!*">
                                                    <br>
                                                    <img class="previewComment" src="" alt="Image Preview" style="display: none;">
                                                    <p class="errorComment error hide">Please select a valid image file.</p>
                                                </div>
                                                <input class="commentInput" type="text" maxlength="1000"/>
                                                <div class="double-buttons">
                                                    <button type="button" onclick="sendComment(${index})">Send</button>
                                                    <button type="button" onclick="resetNewComment(${index})">Cancel</button>
                                                </div>
                                            </form>`

    messageInfos.appendChild(commentContainer)
    post.appendChild(messageInfos);
    output.appendChild(post);
    setCommentContent(index, postData.Comments);
    updateRatio();
}

function sendNewPost() {
    document.getElementById('preview').style.display = 'none';
    const form = document.getElementById('messageCreation');
    const titleInput = document.getElementById('title');
    const textInput = document.getElementById('textInput');

    if (titleInput.value !== '') {
        socketPosts.send(JSON.stringify({
            method: 'post',
            topicID: getTopicId(window.location.pathname),
            title: titleInput.value,
            textContent: textInput.value,
            imgData: imgPost64,
        }));
        document.getElementById('preview').style.display = 'none';
        imgPost64 = '';
        form.reset()
    }
}

document.getElementById('imageInput').addEventListener('change', function (event) {
    const file = event.target.files[0];
    const error = document.getElementById('error');
    const preview = document.getElementById('preview');

    if (file) {
        if (!file.type.startsWith('image/')) {
            error.classList.remove('hide');
            preview.style.display = 'none';
            preview.src = '';
            event.target.value = '';
            return;
        }

        error.classList.add('hide');
        const reader = new FileReader();
        reader.onload = function (e) {
            preview.src = e.target.result;
            preview.style.display = '';
            imgPost64 = e.target.result.split(',')[1];
        };
        reader.readAsDataURL(file);
    } else {
        error.classList.remove('hide');
        preview.style.display = 'none';
        preview.src = '';
    }
});

function getTopicId(str) {
    const segments = str.split('/');

    if (segments.length === 0) return -1
    const number = parseInt(segments[segments.length - 1], 10);
    if (isNaN(number)) return -1

    return number;
}

function filterPost() {
    const button = document.getElementById('filter-button');
    button.innerText = 'All';
    button.setAttribute('onclick', 'allPost()');

    socketPosts.send(JSON.stringify({
        method: 'filter',
        topicID: getTopicId(window.location.pathname),
    }));
}

function allPost() {
    const button = document.getElementById('filter-button');
    button.innerText = 'Filter User';
    button.setAttribute('onclick', 'filterPost()');

    socketPosts.send(JSON.stringify({
        method: 'get',
        topicID: getTopicId(window.location.pathname),
    }));
}