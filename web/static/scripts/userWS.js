const socketUser = new WebSocket("ws://localhost:8080/echo/user")

socketUser.onopen = function () {
    socketUser.send(JSON.stringify({
        method: "get"
    }));
}

socketUser.onmessage = function (e) {
    const data = JSON.parse(e.data);
    updateLogInButton(data.user)
}

function updateLogInButton(dataUser) {
    const  username = document.getElementById("userName")
    const logInButton = document.getElementById('logInButton')
    const logOutButton = document.getElementById('logOutButton')

    if (dataUser) {
        username.innerText = dataUser.Name;
        logInButton.classList.add('hide');
        logOutButton.classList.remove('hide');
    } else {
        username.innerText = '';
        logInButton.classList.remove('hide');
        logOutButton.classList.add('hide');
    }
}

function logOut() {
    window.location.pathname = '/logout';
}