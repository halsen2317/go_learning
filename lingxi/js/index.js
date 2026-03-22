// 全局变量
let currentTheme = localStorage.getItem('theme') || 'light';
let isStreaming = false;
let sessionId = null;
let messageHistory = []; // 用于存储消息历史
let currentImagePreview = null; // 存储当前预览的图片信息
let isUserAtBottom = true; // 跟踪用户是否在底部
let chatMessages = []; // 用于多轮对话的 messages 数组
let isThinkingMode = false; // 思考模式状态

// 初始化
function init() {
    setTheme(currentTheme);

    bindEvents();

    checkApiKey();

    loadChatHistory();
}

// 保存聊天记录到 localStorage
function saveChatHistory() {
    localStorage.setItem('LINGXI_CHAT_HISTORY', JSON.stringify(messageHistory));
}

// 加载聊天记录
function loadChatHistory() {
    const savedHistory = localStorage.getItem('LINGXI_CHAT_HISTORY');
    if (savedHistory) {
        try {
            messageHistory = JSON.parse(savedHistory);
            if (messageHistory.length > 0) {
                document.getElementById('welcomeSection').style.display = 'none';
                document.getElementById('chatSection').style.display = 'block';
                restoreChatHistory(messageHistory);
                history.replaceState({ page: 'chat' }, '对话', '#chat');
            }
        } catch (e) {
            console.error('加载聊天记录失败:', e);
            messageHistory = [];
        }
    }
}

// 初始化页面状态
function initPageState() {
    // 检查当前URL hash或历史状态
    if (window.location.hash === '#chat' || (history.state && history.state.page === 'chat')) {
        // 如果URL中有#chat，显示对话区
        document.getElementById('welcomeSection').style.display = 'none';
        document.getElementById('chatSection').style.display = 'block';
    } else {
        // 默认显示欢迎区
        document.getElementById('welcomeSection').style.display = 'block';
        document.getElementById('chatSection').style.display = 'none';

        // 设置初始历史状态
        history.replaceState({ page: 'welcome' }, '首页', '#welcome');
    }
}

// 检查API Key
function checkApiKey() {
    if (!localStorage.getItem('LINGXI_API_KEY')) {
        const apiKey = prompt('请输入阿里云百炼API Key:');
        if (apiKey) {
            localStorage.setItem('LINGXI_API_KEY', apiKey);
        }
    }
}

// 设置主题
function setTheme(theme) {
    currentTheme = theme;
    localStorage.setItem('theme', theme);
    document.body.className = theme;

    // 更新主题切换按钮图标
    const themeToggle = document.getElementById('themeToggle');
    if (theme === 'dark') {
        themeToggle.innerHTML = '<i class="fas fa-sun"></i>';
    } else {
        themeToggle.innerHTML = '<i class="fas fa-moon"></i>';
    }
}

// 绑定事件
function bindEvents() {
    // 主题切换按钮
    document.getElementById('themeToggle').addEventListener('click', function () {
        const newTheme = currentTheme === 'light' ? 'dark' : 'light';
        setTheme(newTheme);
    });

    // 快捷建议卡片
    document.querySelectorAll('.card').forEach(card => {
        card.addEventListener('click', function () {
            const content = this.dataset.content;
            sendMessage(content);
        });
    });

    // 发送按钮
    document.getElementById('sendBtn').addEventListener('click', function () {
        const input = document.getElementById('messageInput');
        const content = input.value.trim();
        if (content || currentImagePreview) {
            sendMessage(content);
            input.value = '';
            updateSendButton();
        }
    });

    // 输入框变化
    document.getElementById('messageInput').addEventListener('input', updateSendButton);

    // 键盘事件
    document.getElementById('messageInput').addEventListener('keydown', function (e) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            document.getElementById('sendBtn').click();
        }
    });

    // 自动调整textarea高度
    document.getElementById('messageInput').addEventListener('input', function () {
        this.style.height = 'auto';
        this.style.height = Math.min(this.scrollHeight, 120) + 'px';
    });

    // 清除按钮
    document.getElementById('clearBtn').addEventListener('click', clearChat);

    // 思考模式开关
    document.getElementById('thinkingModeToggle').addEventListener('change', function (e) {
        isThinkingMode = e.target.checked;
    });

    // 文件上传
    document.getElementById('fileInput').addEventListener('change', handleFileUpload);

    // 聊天记录滚动事件
    const chatMessages = document.getElementById('chatMessages');
    chatMessages.addEventListener('scroll', function () {
        // 计算用户是否在底部（允许100px的误差）
        const tolerance = 100;
        isUserAtBottom = (chatMessages.scrollHeight - chatMessages.scrollTop - chatMessages.clientHeight) < tolerance;
    });
}

// 显示图片预览
function showImagePreview(imageUrl, fileName) {
    // 移除已有的预览
    const existingPreview = document.querySelector('.image-preview-container');
    if (existingPreview) {
        existingPreview.remove();
    }

    // 创建预览容器
    const previewContainer = document.createElement('div');
    previewContainer.className = 'image-preview-container';

    // 创建图片元素
    const preview = document.createElement('img');
    preview.className = 'image-preview';
    preview.src = imageUrl;
    preview.alt = fileName;

    // 创建文件名标签
    const fileNameLabel = document.createElement('span');
    fileNameLabel.className = 'file-name-label';
    fileNameLabel.textContent = fileName;

    // 创建取消按钮
    const cancelBtn = document.createElement('button');
    cancelBtn.className = 'cancel-preview-btn';
    cancelBtn.innerHTML = '×';
    cancelBtn.onclick = function () {
        previewContainer.remove();
        currentImagePreview = null;
        updateSendButton();
    };

    // 组装预览
    previewContainer.appendChild(preview);
    previewContainer.appendChild(fileNameLabel);
    previewContainer.appendChild(cancelBtn);

    // 添加到输入框上方
    const inputContainer = document.querySelector('.input-container');
    inputContainer.parentNode.insertBefore(previewContainer, inputContainer);

    // 存储当前预览的图片信息
    currentImagePreview = {
        url: imageUrl,
        name: fileName
    };

    updateSendButton();
}

// 添加图片模态框功能
function openImageModal(imageSrc) {
    // 创建模态框
    const modal = document.createElement('div');
    modal.className = 'image-modal';
    modal.onclick = function (e) {
        if (e.target === modal) {
            modal.remove();
        }
    };

    // 创建图片容器
    const imgContainer = document.createElement('div');
    imgContainer.className = 'image-modal-container';

    // 创建图片
    const img = document.createElement('img');
    img.src = imageSrc;
    img.className = 'image-modal-content';

    // 创建关闭按钮
    const closeBtn = document.createElement('span');
    closeBtn.className = 'image-modal-close';
    closeBtn.innerHTML = '×';
    closeBtn.onclick = function () {
        modal.remove();
    };

    // 组装
    imgContainer.appendChild(img);
    imgContainer.appendChild(closeBtn);
    modal.appendChild(imgContainer);
    document.body.appendChild(modal);
}

// 更新发送按钮状态
function updateSendButton() {
    const input = document.getElementById('messageInput');
    const sendBtn = document.getElementById('sendBtn');
    sendBtn.disabled = !input.value.trim() && !currentImagePreview;
}



// 发送消息
function sendMessage(content) {
    let messageContent = content;
    if (currentImagePreview) {
        messageContent = `![${currentImagePreview.name}](${currentImagePreview.url})${content ? '\n\n' + content : ''}`;

        const existingPreview = document.querySelector('.image-preview-container');
        if (existingPreview) {
            existingPreview.remove();
        }
        currentImagePreview = null;
        updateSendButton();
    }

    switchToChatView();

    addMessage('user', messageContent);
    messageHistory.push({ type: 'user', content: messageContent });

    scrollToBottom();

    sendToAI(messageContent);
}

// 切换到对话视图
function switchToChatView() {
    // 如果已经在对话视图，不重复添加历史状态
    if (document.getElementById('welcomeSection').style.display !== 'none') {
        // 隐藏欢迎区，显示对话区
        document.getElementById('welcomeSection').style.display = 'none';
        document.getElementById('chatSection').style.display = 'block';

        // 添加历史记录，支持浏览器后退
        history.pushState({
            page: 'chat',
            messages: messageHistory, // 保存当前消息历史
            sessionId: sessionId
        }, '对话', '#chat');
    }
}

// 切换到欢迎视图
function switchToWelcomeView() {
    // 清空对话区
    document.getElementById('chatMessages').innerHTML = '';

    // 清空消息历史
    messageHistory = [];

    // 重置sessionId
    sessionId = null;

    // 显示欢迎区，隐藏对话区
    document.getElementById('welcomeSection').style.display = 'block';
    document.getElementById('chatSection').style.display = 'none';

    // 添加历史记录，支持浏览器后退
    history.pushState({ page: 'welcome' }, '首页', '#welcome');
}

// 添加消息到对话区
function addMessage(type, content) {
    const chatMessages = document.getElementById('chatMessages');
    const messageDiv = document.createElement('div');
    messageDiv.className = `message ${type}`;

    let messageContent = '';
    if (type === 'user') {
        // 检查是否包含图片
        const imageMatch = content.match(/!\[(.*?)\]\((data:image\/[^)]+)\)/);
        if (imageMatch) {
            const [, fileName, imageData] = imageMatch;
            const textContent = content.replace(/!\[.*?\]\(data:image\/[^)]+\)/, '').trim();

            let innerContent = `
                <div class="image-message">
                    <img src="${imageData}" alt="${fileName}" class="chat-image" onclick="openImageModal('${imageData}')">
                    <div class="image-filename">${fileName}</div>
                </div>
            `;

            if (textContent) {
                innerContent += `<div class="text-message">${textContent}</div>`;
            }

            messageContent = `
                <div class="message-wrapper">
                    <div class="message-content">${innerContent}</div>
                    <div class="avatar">你</div>
                </div>
            `;
        } else {
            messageContent = `
                <div class="message-wrapper">
                    <div class="message-content">${content}</div>
                    <div class="avatar">你</div>
                </div>
            `;
        }
    } else {
        messageContent = `
            <div class="avatar">AI</div>
            <div class="message-content" id="aiMessage-${Date.now()}">${content}</div>
        `;
    }

    messageDiv.innerHTML = messageContent;
    chatMessages.appendChild(messageDiv);

    // 如果是图片消息，确保图片加载完成
    if (type === 'user' && content.startsWith('![')) {
        const img = messageDiv.querySelector('img');
        if (img) {
            img.onload = function () {
                scrollToBottom();
            };
        }
    }

    return messageDiv;
}

// 滚动到底部
function scrollToBottom() {
    // 只有当用户在底部时才滚动
    if (isUserAtBottom) {
        const chatMessages = document.getElementById('chatMessages');
        chatMessages.scrollTop = chatMessages.scrollHeight;
    }
}

// 发送到AI
async function sendToAI(content) {
    const apiKey = localStorage.getItem('LINGXI_API_KEY');

    if (!apiKey) {
        addMessage('ai', '请先设置API Key');
        scrollToBottom();
        return;
    }

    const aiMessageDiv = addMessage('ai', '');
    const aiMessageContent = aiMessageDiv.querySelector('.message-content');
    aiMessageContent.innerHTML = '';

    // 创建停止按钮并放在输入框内
    const stopBtn = document.createElement('button');
    stopBtn.className = 'stop-btn';
    stopBtn.innerHTML = '<i class="fas fa-stop"></i>';
    stopBtn.title = '停止生成';
    stopBtn.style.opacity = '0';
    stopBtn.style.transform = 'scale(0.8)';
    stopBtn.style.transition = 'all 0.3s ease';
    const inputContainer = document.querySelector('.input-container');

    stopBtn.addEventListener('click', function () {
        isStreaming = false;
        if (controller) {
            controller.abort();
        }
    });

    // 隐藏发送按钮，显示停止按钮
    const sendBtn = document.getElementById('sendBtn');
    sendBtn.style.opacity = '0';
    sendBtn.style.transform = 'scale(0.8)';
    sendBtn.style.transition = 'all 0.3s ease';
    setTimeout(() => {
        sendBtn.style.display = 'none';
        inputContainer.appendChild(stopBtn);
        setTimeout(() => {
            stopBtn.style.opacity = '1';
            stopBtn.style.transform = 'scale(1)';
        }, 50);
    }, 300);

    isStreaming = true;
    let fullResponse = '';
    let thinkingContent = '';
    let isAnswering = false;

    messageHistory.push({ type: 'ai', content: '' });

    const controller = new AbortController();

    let model = 'qwen-plus';
    let messageContent = content;

    const imageMatch = content.match(/!\[(.*?)\]\((data:image\/[^)]+)\)/);
    const hasImage = !!imageMatch;

    // 构建请求的消息数组
    let requestMessages = [];

    if (hasImage) {
        model = 'qwen3.5-plus';
        const imageData = imageMatch[2];
        const textContent = content.replace(/!\[.*?\]\(data:image\/[^)]+\)/, '').trim();

        messageContent = [
            {
                type: 'image_url',
                image_url: {
                    url: imageData
                }
            }
        ];

        if (textContent) {
            messageContent.push({
                type: 'text',
                text: textContent
            });
        }

        // 图片对话不使用多轮，只发送当前消息
        requestMessages = [{ role: 'user', content: messageContent }];
    } else {
        // 纯文本对话使用多轮
        chatMessages.push({ role: 'user', content: content });
        requestMessages = [...chatMessages];
    }

    // 创建思考内容容器
    let thinkingContentDiv = null;
    if (model === 'qwen-plus' && isThinkingMode) {
        thinkingContentDiv = document.createElement('div');
        thinkingContentDiv.className = 'thinking-content';
        aiMessageContent.appendChild(thinkingContentDiv);
    }

    try {
        const requestBody = {
            model: model,
            messages: requestMessages,
            stream: true,
            stream_options: {
                include_usage: true
            }
        };

        // 只为 qwen-plus 开启思考模式
        if (model === 'qwen-plus' && isThinkingMode) {
            requestBody.enable_thinking = true;
        }

        const response = await fetch('https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${apiKey}`
            },
            body: JSON.stringify(requestBody),
            signal: controller.signal
        });

        // 检查响应是否成功
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }

        // 获取响应的reader
        const reader = response.body.getReader();
        const decoder = new TextDecoder('utf-8');

        let buffer = ''; // 用于存储不完整的数据块

        while (isStreaming) {
            const { done, value } = await reader.read();

            if (done) {
                break;
            }

            // 解码二进制数据
            const chunk = decoder.decode(value, { stream: true });
            buffer += chunk;

            // 按行分割处理（SSE格式）
            const lines = buffer.split('\n');
            buffer = lines.pop() || ''; // 保留最后不完整的行

            for (const line of lines) {
                const trimmedLine = line.trim();
                if (!trimmedLine || trimmedLine === '') continue;

                // 解析SSE数据
                if (trimmedLine.startsWith('data: ')) {
                    const data = trimmedLine.slice(6);

                    // 检查是否为结束标记
                    if (data === '[DONE]') {
                        continue;
                    }

                    try {
                        const parsedData = JSON.parse(data);

                        // 提取内容
                        if (parsedData.choices && parsedData.choices[0]) {
                            const delta = parsedData.choices[0].delta;

                            // 处理思考内容
                            if (delta.reasoning_content !== undefined && delta.reasoning_content !== null) {
                                if (!isAnswering && thinkingContentDiv) {
                                    const reasoningChunk = delta.reasoning_content;
                                    thinkingContent += reasoningChunk;
                                    thinkingContentDiv.textContent = thinkingContent;
                                    scrollToBottom();
                                }
                            }

                            // 处理回复内容
                            if (delta.content !== undefined && delta.content) {
                                if (!isAnswering) {
                                    isAnswering = true;
                                }
                                const contentChunk = delta.content;
                                fullResponse += contentChunk;

                                // 直接渲染Markdown
                                aiMessageContent.innerHTML = (thinkingContentDiv ? thinkingContentDiv.outerHTML : '') + marked.parse(fullResponse);
                                scrollToBottom();
                            }
                        }

                        // 可选：处理使用量信息
                        if (parsedData.usage) {
                            console.log('Token使用量:', parsedData.usage);
                        }

                    } catch (parseError) {
                        console.warn('解析数据失败:', parseError, data);
                    }
                }
            }
        }

        if (fullResponse) {
            // 最终渲染，包含思考内容和回复内容
            aiMessageContent.innerHTML = (thinkingContentDiv ? thinkingContentDiv.outerHTML : '') + marked.parse(fullResponse);

            const lastMessage = messageHistory[messageHistory.length - 1];
            if (lastMessage && lastMessage.type === 'ai') {
                lastMessage.content = fullResponse;
            }

            // 纯文本对话时，将AI回复加入多轮对话上下文
            if (!hasImage) {
                chatMessages.push({ role: 'assistant', content: fullResponse });
            }

            highlightCode();
            addCopyButtons();
            scrollToBottom();
        }

    } catch (error) {
        if (error.name === 'AbortError') {
            aiMessageContent.textContent = fullResponse || '已停止生成';
        } else {
            console.error('流式传输错误:', error);
            aiMessageContent.textContent = `错误: ${error.message}`;
        }

        const lastMessage = messageHistory[messageHistory.length - 1];
        if (lastMessage && lastMessage.type === 'ai') {
            lastMessage.content = fullResponse || '已停止生成';
        }

        // 出错时，如果是纯文本对话，移除刚才添加的用户消息
        if (!hasImage && chatMessages.length > 0 && chatMessages[chatMessages.length - 1].role === 'user') {
            chatMessages.pop();
        }
    } finally {
        isStreaming = false;
        // 淡出停止按钮
        if (stopBtn) {
            stopBtn.style.opacity = '0';
            stopBtn.style.transform = 'scale(0.8)';
            setTimeout(() => {
                stopBtn.remove();
                // 显示发送按钮
                const sendBtn = document.getElementById('sendBtn');
                sendBtn.style.display = 'flex';
                setTimeout(() => {
                    sendBtn.style.opacity = '1';
                    sendBtn.style.transform = 'scale(1)';
                }, 50);
            }, 300);
        }
        saveChatHistory();
    }
}

// 处理文件上传
function handleFileUpload(e) {
    const file = e.target.files[0];
    if (!file) return;

    // 检查文件类型
    if (!file.type.startsWith('image/')) {
        alert('请上传图片文件');
        e.target.value = '';
        return;
    }

    // 检查文件大小（限制为5MB）
    if (file.size > 5 * 1024 * 1024) {
        alert('图片大小不能超过5MB');
        e.target.value = '';
        return;
    }

    const reader = new FileReader();

    reader.onload = function (e) {
        try {
            // 获取完整的Base64数据
            const imageUrl = e.target.result;

            // 验证Base64数据是否完整
            if (!imageUrl || !imageUrl.startsWith('data:image/')) {
                throw new Error('无效的图片数据');
            }

            // 显示图片预览
            showImagePreview(imageUrl, file.name);

        } catch (error) {
            console.error('图片处理错误:', error);
            alert('图片处理失败，请重试');
        }
    };

    reader.onerror = function () {
        alert('读取文件失败');
    };

    // 以DataURL格式读取文件
    reader.readAsDataURL(file);

    // 重置文件输入
    e.target.value = '';
}

// 清除对话
function clearChat() {
    localStorage.removeItem('LINGXI_CHAT_HISTORY');
    chatMessages = []; // 重置多轮对话上下文
    switchToWelcomeView();
}

// 高亮代码
function highlightCode() {
    document.querySelectorAll('pre code').forEach((block) => {
        // 保存原始代码内容
        const code = block.textContent;

        // 添加行号
        const lines = code.split('\n');
        const linesWithNumbers = lines.map(line => `<span class="line">${line}</span>`).join('\n');
        block.innerHTML = linesWithNumbers;

        // 高亮代码
        hljs.highlightBlock(block);

        // 获取语言，去掉 language- 前缀
        let language = block.className.replace('hljs', '').trim() || 'plaintext';
        language = language.replace(/^language-/, '');

        // 为pre标签添加data-language属性
        const pre = block.parentElement;
        pre.setAttribute('data-language', language);
    });
}

// 添加复制按钮
function addCopyButtons() {
    document.querySelectorAll('pre').forEach((pre) => {
        if (!pre.querySelector('.copy-btn')) {
            const copyBtn = document.createElement('button');
            copyBtn.className = 'copy-btn';
            copyBtn.textContent = '复制';
            copyBtn.addEventListener('click', function () {
                const code = pre.querySelector('code').textContent;
                navigator.clipboard.writeText(code).then(() => {
                    this.textContent = '已复制';
                    setTimeout(() => {
                        this.textContent = '复制';
                    }, 2000);
                });
            });
            pre.appendChild(copyBtn);
        }
    });
}

// 恢复对话历史
function restoreChatHistory(messages) {
    const chatMessages = document.getElementById('chatMessages');
    chatMessages.innerHTML = '';

    messages.forEach(msg => {
        const messageDiv = document.createElement('div');
        messageDiv.className = `message ${msg.type}`;

        let messageContent = '';
        if (msg.type === 'user') {
            const imageMatch = msg.content.match(/!\[(.*?)\]\((data:image\/[^)]+)\)/);
            if (imageMatch) {
                const [, fileName, imageData] = imageMatch;
                const textContent = msg.content.replace(/!\[.*?\]\(data:image\/[^)]+\)/, '').trim();

                let innerContent = `
                    <div class="image-message">
                        <img src="${imageData}" alt="${fileName}" class="chat-image" onclick="openImageModal('${imageData}')">
                        <div class="image-filename">${fileName}</div>
                    </div>
                `;

                if (textContent) {
                    innerContent += `<div class="text-message">${textContent}</div>`;
                }

                messageContent = `
                    <div class="message-wrapper">
                        <div class="message-content">${innerContent}</div>
                        <div class="avatar">你</div>
                    </div>
                `;
            } else {
                messageContent = `
                    <div class="message-wrapper">
                        <div class="message-content">${msg.content}</div>
                        <div class="avatar">你</div>
                    </div>
                `;
            }
        } else {
            messageContent = `
                <div class="avatar">AI</div>
                <div class="message-content">${marked.parse(msg.content)}</div>
            `;
        }

        messageDiv.innerHTML = messageContent;
        chatMessages.appendChild(messageDiv);
    });

    highlightCode();
    addCopyButtons();
    scrollToBottom();
}

// 处理浏览器前进/后退
window.addEventListener('popstate', function (e) {
    if (e.state) {
        if (e.state.page === 'welcome') {
            // 切换到欢迎视图但不添加历史记录
            document.getElementById('welcomeSection').style.display = 'block';
            document.getElementById('chatSection').style.display = 'none';
            document.getElementById('chatMessages').innerHTML = '';
            messageHistory = [];
            sessionId = null;
        } else if (e.state.page === 'chat') {
            // 切换到对话视图
            document.getElementById('welcomeSection').style.display = 'none';
            document.getElementById('chatSection').style.display = 'block';

            // 如果有保存的消息历史，恢复它
            if (e.state.messages && e.state.messages.length > 0) {
                messageHistory = e.state.messages;
                sessionId = e.state.sessionId || null;
                restoreChatHistory(messageHistory);
            }
        }
    } else {
        // 如果没有state，默认显示欢迎页
        document.getElementById('welcomeSection').style.display = 'block';
        document.getElementById('chatSection').style.display = 'none';
        document.getElementById('chatMessages').innerHTML = '';
        messageHistory = [];
        sessionId = null;
    }
});

// 初始化应用
window.addEventListener('DOMContentLoaded', init);