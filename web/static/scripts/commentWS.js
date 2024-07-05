const socketComment = new WebSocket("ws://localhost:8080/echo/commentary");
let imgComment64 = '';

function sendComment(index) {
    console.log('test')
    const postID = parseInt(document.querySelectorAll('.post')[index].getAttribute('data-ID'))
    const textInput = document.querySelectorAll('.commentInput')[index]

    socketComment.send(JSON.stringify({
        postID: postID,
        userID: 1,
        textContent: textInput.value,
        imgData: imgComment64,
    }));
    imgComment64 = '';
}

function toggleComment(index) {
    const rightSvgPath = `<path d="m12.14 8.753-5.482 4.796c-.646.566-1.658.106-1.658-.753V3.204a1 1 0 0 1 1.659-.753l5.48 4.796a1 1 0 0 1 0 1.506z"/>`
    const downSvgPath = `<path d="M7.247 11.14 2.451 5.658C1.885 5.013 2.345 4 3.204 4h9.592a1 1 0 0 1 .753 1.659l-4.796 5.48a1 1 0 0 1-1.506 0z"/>`

    const button = document.querySelectorAll('.show-comment-button')[index];
    const content = document.querySelectorAll('.comment-content')[index];

    if (content.classList.contains('hide')) {
        content.classList.remove('hide');
        button.querySelector('.arrow').innerHTML = downSvgPath;
    } else {
        content.classList.add('hide');
        button.querySelector('.arrow').innerHTML = rightSvgPath;
    }
}

function resetNewComment(index) {
    document.querySelectorAll('.new-comment-button')[index].classList.remove('hide');
    const form = document.querySelectorAll('.new-comment-form')[index];
    form.reset();
    form.classList.add('hide');
}

function newComment(index) {
    const button = document.querySelectorAll('.new-comment-button')[index];
    button.classList.add('hide');

    const newCommentForms = document.querySelectorAll('.new-comment-form');
    newCommentForms.forEach((form, i) => {
        if (i === index) form.classList.remove('hide');
        else resetNewComment(i)
    });
}

function imgCommentUpdate(index) {
    const inputElement = document.querySelectorAll('.commentImage')[index];
    const file = inputElement.files[0];
    const error = document.querySelectorAll('.errorComment')[index];
    const preview = document.querySelectorAll('.previewComment')[index];

    if (file) {
        if (!file.type.startsWith('image/')) {
            error.classList.remove('hide');
            preview.style.display = 'none';
            preview.src = '';
            inputElement.value = '';
            return;
        }

        error.classList.add('hide');
        const reader = new FileReader();
        reader.onload = function (e) {
            preview.src = e.target.result;
            preview.style.display = '';
            imgComment64 = e.target.result.split(',')[1];
        };
        reader.readAsDataURL(file);
    } else {
        error.classList.remove('hide');
        preview.style.display = 'none';
        preview.src = '';
    }
}
