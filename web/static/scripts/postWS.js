const output = document.getElementById('commentSection');
const socketPosts = new WebSocket('ws://localhost:8080/echo/post');
let imgPost64 = '';

socketPosts.onopen = function () {
    socketPosts.send(JSON.stringify({
        method: 'get',
        topicID: getTopicId(window.location.pathname),
    }));
};

socketPosts.onmessage = function (e) {
    output.innerHTML = ''
    const postList = e.data !== 'null' ? JSON.parse(e.data) : [];
    setPosts(postList)
};

function setPosts(postList) {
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
    const postRating = `<div class="postRating">
            <p class="postScore">rating</p>
            <button class="like" type="button">👍</button>
            <button class="dislike" type="button">👎</button>
        </div>`

    if (postList != null)
        postList.forEach((postData, index) => {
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
            messageInfos.innerHTML += `<div class='postTitle'><h4>${postData.Title}</h4><p>posted on ${date}</p></div>`;
            messageInfos.innerHTML += `<div>`
            if (postData.TextContent) {
                const messageText = document.createElement('p');
                messageText.textContent = postData.TextContent;
                messageInfos.appendChild(messageText);
            }
            if (postData.ImgContent)
                messageInfos.innerHTML += `<img src="/static/img/${postData.ImgContent}" alt="post image"/>`
            messageInfos.innerHTML += `</div>`

            messageInfos.innerHTML += postRating;

            const commentContainer = document.createElement('div');
            commentContainer.classList.add('comment-container');

            const commentButtons = document.createElement('div');
            commentButtons.classList.add('comment-buttons', 'double-buttons');
            commentButtons.innerHTML += `<button class="show-comment-button" onclick="toggleComment(${index})">
                                            <pre>Comments (${(postData.Comments) ? postData.Comments.length : 0})</pre>
                                            <svg class="arrow" xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="" viewBox="0 0 16 16">
                                                <path d="m12.14 8.753-5.482 4.796c-.646.566-1.658.106-1.658-.753V3.204a1 1 0 0 1 1.659-.753l5.48 4.796a1 1 0 0 1 0 1.506z"/>
                                              </svg>
                                        </button>`
            commentButtons.innerHTML += `<button class="new-comment-button" type="button" onclick="newComment(${index})">New Commentary</button>`;
            commentContainer.appendChild(commentButtons);

            const commentContent = document.createElement('div');
            commentContent.classList.add('comment-content', 'hide');
            if (postData.Comments)
                postData.Comments.forEach((commentData) => {
                    const comment = document.createElement('div');
                    const dateComment = new Date(commentData.Date);
                    comment.innerHTML += `<div class="postTitle"><h4>${commentData.User.Name}</h4><p>posted on ${dateComment}</p></div>`;
                    if (commentData.TextContent)
                        comment.innerHTML += `<p>${commentData.TextContent}</p>`;
                    if (commentData.ImgContent)
                        comment.innerHTML += `<img src="/static/img/${commentData.ImgContent}" alt="comment image">`;
                    commentContent.appendChild(comment);
                });
            commentContainer.appendChild(commentContent);

            commentContainer.innerHTML += `<form class="new-comment-form hide" onsubmit="sendComment(${index})">
                                                <div>
                                                    <input type="file" class="commentImage" onchange="imgCommentUpdate(${index})" accept="image/!*">
                                                    <img class="previewComment" src="" alt="Image Preview" style="display: none;">
                                                    <p class="errorComment error hide">Please select a valid image file.</p>
                                                </div>
                                                <input class="commentInput" type="text" />
                                                <div class="double-buttons">
                                                    <button type="submit">Send</button>
                                                    <button type="button" onclick="resetNewComment(${index})">Cancel</button>
                                                </div>
                                            </form>`

            messageInfos.appendChild(commentContainer)
            post.appendChild(messageInfos);

            output.appendChild(post);
        });
    else console.error('postList not found');
}

function sendNewPost() {
    const titleInput = document.getElementById('title');
    const textInput = document.getElementById('textInput');

    socketPosts.send(JSON.stringify({
        method: 'post',
        topicID: getTopicId(window.location.pathname),
        title: titleInput.value,
        textContent: textInput.value,
        imgData: imgPost64,
    }));
    imgPost64 = '';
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
