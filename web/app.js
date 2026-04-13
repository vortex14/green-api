const responseEl = document.getElementById("response");

function getCommonCredentials() {
  return {
    idInstance: document.getElementById("idInstance").value.trim(),
    apiTokenInstance: document.getElementById("apiTokenInstance").value.trim()
  };
}

async function callMethod(url, payload) {
  try {
    const res = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });

    const text = await res.text();
    try {
      const json = JSON.parse(text);
      responseEl.value = JSON.stringify(json, null, 2);
    } catch {
      responseEl.value = text;
    }
  } catch (err) {
    responseEl.value = JSON.stringify({ error: err.message }, null, 2);
  }
}

document.getElementById("getSettings").addEventListener("click", () => {
  callMethod("/api/v1/getSettings", getCommonCredentials());
});

document.getElementById("getStateInstance").addEventListener("click", () => {
  callMethod("/api/v1/getStateInstance", getCommonCredentials());
});

document.getElementById("sendMessage").addEventListener("click", () => {
  callMethod("/api/v1/sendMessage", {
    ...getCommonCredentials(),
    chatId: document.getElementById("sendMessageChatId").value.trim(),
    message: document.getElementById("sendMessageText").value
  });
});

document.getElementById("sendFileByUrl").addEventListener("click", () => {
  callMethod("/api/v1/sendFileByUrl", {
    ...getCommonCredentials(),
    chatId: document.getElementById("sendFileChatId").value.trim(),
    urlFile: document.getElementById("sendFileUrl").value.trim()
  });
});
