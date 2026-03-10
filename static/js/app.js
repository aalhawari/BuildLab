document.addEventListener("DOMContentLoaded", () => {
  const dropzone = document.querySelector("[data-dropzone]");
  const fileInput = document.querySelector("[data-file-input]");
  const fileName = document.querySelector("[data-file-name]");

  if (dropzone && fileInput && fileName) {
    const setName = (file) => {
      fileName.textContent = file ? file.name : "No file selected";
    };

    fileInput.addEventListener("change", () => setName(fileInput.files[0]));
    dropzone.addEventListener("dragover", (event) => {
      event.preventDefault();
      dropzone.classList.add("border-brand", "bg-brand/5");
    });
    dropzone.addEventListener("dragleave", () => {
      dropzone.classList.remove("border-brand", "bg-brand/5");
    });
    dropzone.addEventListener("drop", (event) => {
      event.preventDefault();
      dropzone.classList.remove("border-brand", "bg-brand/5");
      if (event.dataTransfer.files.length > 0) {
        fileInput.files = event.dataTransfer.files;
        setName(event.dataTransfer.files[0]);
      }
    });
  }

  const workspace = document.querySelector("[data-project-id]");
  const chatForm = document.getElementById("chat-form");
  const chatInput = document.getElementById("chat-input");
  const chatLog = document.getElementById("chat-log");
  const progressLabel = document.getElementById("progress-label");
  const progressBarWrap = document.getElementById("progress-bar-wrap");

  if (workspace && chatForm && chatInput && chatLog) {
    const projectId = workspace.getAttribute("data-project-id");
    const socketProtocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const socket = new WebSocket(`${socketProtocol}//${window.location.host}/projects/${projectId}/socket`);

    const appendMessage = (author, body, type) => {
      const item = document.createElement("div");
      item.className = "rounded-2xl bg-white p-3 text-sm text-slate-700 shadow-sm";
      item.innerHTML = `<strong class="text-slate-900">${author}</strong><div class="mt-1">${body}</div><div class="mt-1 text-xs uppercase tracking-[0.2em] text-slate-400">${type}</div>`;
      chatLog.appendChild(item);
      chatLog.scrollTop = chatLog.scrollHeight;
    };

    socket.addEventListener("message", (event) => {
      const payload = JSON.parse(event.data);
      if (payload.type === "progress" && progressLabel && progressBarWrap) {
        const value = Number(payload.body);
        progressLabel.textContent = `${value}%`;
        progressBarWrap.innerHTML = `<div class="rounded-full bg-slate-200"><div class="h-3 rounded-full bg-brand" style="width:${value}%"></div></div>`;
        appendMessage(payload.author, `updated progress to ${value}%`, payload.type);
        return;
      }

      appendMessage(payload.author, payload.body, payload.type);
    });

    chatForm.addEventListener("submit", (event) => {
      event.preventDefault();
      const body = chatInput.value.trim();
      if (!body) {
        return;
      }
      socket.send(JSON.stringify({ body }));
      chatInput.value = "";
    });
  }
});
