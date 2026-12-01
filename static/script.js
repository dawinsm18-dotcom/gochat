
const connectionStatus = document.getElementById("connectionStatus");
const statusDot = document.querySelector(".status-dot");

const loginScreen = document.getElementById("loginScreen");
const chatScreen = document.getElementById("chatScreen");

const usernameInput = document.getElementById("username");
const joinBtn = document.getElementById("joinBtn");
const leaveBtn = document.getElementById("leaveBtn");
const loginError = document.getElementById("loginError");

const activeUsers = document.getElementById("activeUsers");
const onlineCount = document.getElementById("onlineCount");

const previousUsers = document.getElementById("previousUsers");
const historyBtn = document.getElementById("historyBtn");

const messages = document.getElementById("messages");
const messageForm = document.getElementById("messageForm");
const messageInput = document.getElementById("messageInput");

let socket = null;
let username = "";

// Update connection status.
function setStatus(connected) {
    connectionStatus.textContent =
        connected ? "Connected" : "Disconnected";

    statusDot.classList.toggle("connected", connected);
}

// Update currently active users.
function updateActiveUsers(users) {
    activeUsers.replaceChildren();
    onlineCount.textContent = users.length;

    users.forEach(function (name) {
        const user = document.createElement("div");
        user.className = "active-user";

        const avatar = document.createElement("div");
        avatar.className = "user-avatar";
        avatar.textContent = name.charAt(0).toUpperCase();

        const userName = document.createElement("span");

        userName.textContent =
            name.toLowerCase() === username.toLowerCase()
                ? name + " (You)"
                : name;

        const indicator = document.createElement("span");
        indicator.className = "online-indicator";

        user.appendChild(avatar);
        user.appendChild(userName);
        user.appendChild(indicator);

        activeUsers.appendChild(user);
    });
}

// Update previous users.
function updatePreviousUsers(users) {
    previousUsers.replaceChildren();

    if (users.length === 0) {
        previousUsers.textContent = "No previous users yet.";
        return;
    }

    users.forEach(function (name) {
        const user = document.createElement("div");
        user.className = "previous-user";

        const icon = document.createElement("span");
        icon.textContent = "👤";

        const userName = document.createElement("span");
        userName.textContent = name;

        user.appendChild(icon);
        user.appendChild(userName);

        previousUsers.appendChild(user);
    });
}

// Display received chat messages.
function addMessage(data) {
    const message = document.createElement("div");

    message.className =
        data.username.toLowerCase() === username.toLowerCase()
            ? "message own"
            : "message";

    const info = document.createElement("div");
    info.className = "message-info";

    const sender = document.createElement("strong");
    sender.textContent = data.username;

    const time = document.createElement("span");
    time.textContent = data.time;

    info.appendChild(sender);
    info.appendChild(time);

    const text = document.createElement("div");
    text.className = "message-text";
    text.textContent = data.text;

    message.appendChild(info);
    message.appendChild(text);

    messages.appendChild(message);
    messages.scrollTop = messages.scrollHeight;
}

// Connect to GoChat WebSocket server.
function connect() {

    // Prevent duplicate connections.
    if (
        socket &&
        socket.readyState !== WebSocket.CLOSED
    ) {
        return;
    }

    username = usernameInput.value.trim();

    if (!username || username.length > 30) {
        loginError.textContent =
            "Enter a username (1-30 characters).";
        return;
    }

    // Automatically detect local or deployed environment.
    const protocol =
        location.protocol === "https:" ? "wss:" : "ws:";

    // Use the same domain as the Go server.
    const url =
        `${protocol}//${location.host}/ws?username=${encodeURIComponent(username)}`;

    const ws = new WebSocket(url);

    socket = ws;

    joinBtn.disabled = true;
    loginError.textContent = "Connecting...";

    // Connection established.
    ws.onopen = function () {

        loginScreen.classList.add("hidden");
        chatScreen.classList.remove("hidden");

        loginError.textContent = "";

        setStatus(true);

        messageInput.focus();
    };

    // Receive messages from Go backend.
    ws.onmessage = function (event) {

        try {
            const data = JSON.parse(event.data);

            if (data.type === "presence") {
                updateActiveUsers(data.users || []);
            }

            else if (data.type === "history") {
                updatePreviousUsers(data.users || []);
            }

            else if (data.type === "chat") {
                addMessage(data);
            }

            else if (data.type === "error") {
                loginError.textContent = data.text;
                ws.close();
            }

        } catch (error) {
            console.error(
                "Invalid WebSocket message:",
                error
            );
        }
    };

    // Connection closed.
    ws.onclose = function () {

        setStatus(false);

        updateActiveUsers([]);

        // Avoid changing the state of a newer connection.
        if (socket === ws) {
            socket = null;

            joinBtn.disabled = false;

            chatScreen.classList.add("hidden");
            loginScreen.classList.remove("hidden");
        }
    };

    // Connection error.
    ws.onerror = function (error) {

        console.error("WebSocket error:", error);

        loginError.textContent =
            "Connection failed. Check the server.";

        setStatus(false);
    };
}

// Join button.
joinBtn.addEventListener("click", connect);

// Enter username using keyboard.
usernameInput.addEventListener("keydown", function (event) {

    if (event.key === "Enter") {
        connect();
    }
});

// Send chat messages.
messageForm.addEventListener("submit", function (event) {

    event.preventDefault();

    const text = messageInput.value.trim();

    if (
        !text ||
        !socket ||
        socket.readyState !== WebSocket.OPEN
    ) {
        return;
    }

    socket.send(JSON.stringify({ text }));

    messageInput.value = "";
    messageInput.focus();
});

// Toggle previous users.
historyBtn.addEventListener("click", function () {

    previousUsers.classList.toggle("hidden");

    historyBtn.textContent =
        previousUsers.classList.contains("hidden")
            ? "Show Previous Users"
            : "Hide Previous Users";
});

// Leave chat.
leaveBtn.addEventListener("click", function () {

    if (socket) {
        socket.close();
    }
});
