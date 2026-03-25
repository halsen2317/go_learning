### 1. 项目基本信息

**姓名：**卫昱君      **学校：**华中师范大学      **学号：**2024114320

#### 任务完成流程

| 阶段  | 核心目标               | 关键产出                                                     |
| :---- | :--------------------- | :----------------------------------------------------------- |
| **1** | 页面初始框架搭建       | 完成首页欢迎区、对话区、底部输入区的静态布局，实现主题切换基础功能 |
| **2** | 接入百炼大模型         | 实现流式响应、打字机效果、中断生成等核心功能                 |
| **3** | UI交互优化             | 完成浏览器导航支持、Markdown渲染、代码块高亮与复制功能       |
| **4** | 会话功能增强           | 实现多轮会话、思考模式、图片上传解析，引入混合模型策略       |
| **5** | 用户体验完善、细节优化 | 完成聊天记录持久化、智能滚动、动画过渡、键盘快捷键等细节优化 |

#### 流程图

<img src=".\assets\流程图.png" alt="流程图" style="zoom:38%;" />

---

### 2. 开发任务索引

本次作业实现了一个仿灵犀 AI 的智能对话助手，主要完成了以下功能模块：

#### 2.1 对话功能

- 支持**多轮智能问答**，所有对话记录自动保存至本地存储（localStorage），刷新页面后不丢失。

<img src="./assets/多轮会话.png" alt="多轮会话" style="zoom: 25%;" />

- 提供**“思考模式”**开关，用户可自由控制是否让 AI 展示推理过程。

<img src="./assets/思考模式.png" alt="思考模式" style="zoom: 25%;" />

- 配置**模型自动选择**，根据用户输入是否包含图片，自动选择不同的模型，实现资源优化配置。用户输入文字时使用qwen-plus，包含图片时使用 qwen3.5-plus 模型。
- 实现**流式响应与打字机效果**，AI 回复内容逐字呈现，增强交互体验。

#### 2.2 输入区

- 输入框固定在页面底部，始终可见。发送按钮仅在输入框有内容时显示，**避免空提交**。
- 支持图片上传功能，用户可**上传图片并预览**，便于图文结合提问。

<img src="./assets/图片上传.png" alt="图片上传" style="zoom:25%;" />

- **按钮过渡：**AI 响应过程中，发送按钮自动切换为“中断”按钮，支持用户中断生成；生成完成后恢复为发送状态。
- 提供“**清除对话**”按钮，一键清空当前会话并返回首页状态。

<img src="./assets/清除会话.png" alt="清除会话" style="zoom:25%;" />

#### 2.3 数据持久化与历史记录

- **聊天记录存储：**当前页面的聊天记录在刷新后自动恢复并渲染，保证会话连续性。
- **浏览器导航：**支持浏览器前进/后退导航，用户可通过浏览器按钮在不同页面状态间切换。

#### 2.4 UI部分

##### 1. 首页布局与交互

- 设计并实现了欢迎页面，包含渐变色文字效果的标题与副标题。
- 在首页下方横向排列四张快捷建议卡片，每张卡片配有不同颜色的图标，用户点击后可将预设问题快速发送给 AI，优化交互便捷性。

<img src="./assets/首页.png" alt="首页" style="zoom: 15%;" /><img src="./assets/夜间模式.png" alt="夜间模式" style="zoom:15%;" />

##### 2. 主题切换

- 消息展示采用气泡布局：用户消息靠右显示，AI 回复靠左显示并带有头像，清晰区分对话角色。
- 实现深色与浅色两种主题模式，用户可一键切换，主题偏好自动保存至本地存储，刷新页面后保持一致。

##### 3. Markdown 渲染与代码块高亮

- AI 返回的内容支持完整Markdown解析与渲染，包括标题、表格、列表、引用、代码块等常见格式。

<img src="./assets/表格.png" alt="表格" style="zoom:25%;" />

- 对代码块实现语法高亮，并在左上角显示**代码语言**，右上角添加“**复制**”按钮，方便用户快速复制代码内容。

<img src="./assets/代码高亮.png" alt="代码高亮" style="zoom: 33%;" />

#### 2.5 其它细节

- **键盘快捷键：**支持常用键盘操作：按 `Enter` 快速发送消息，按 `Shift + Enter` 实现换行输入，提升操作效率。
- **页面滚动：**在 AI 生成长内容时，实现了智能滚动功能，当用户未主动干预时，AI 生成的新内容会自动滚动到底部，始终展示最新消息；当用户向上滚动浏览历史消息时，即使有新内容追加也不会自动滚动，避免干扰用户阅读；当用户手动滚动回底部，自动滚动功能重新激活，继续跟随新内容的生成

---

### 3. 核心技术实现

#### 3.1 对话功能增强

#####  1. 多轮会话

多轮会话的核心在于维护一个 `messageHistory` 数组，记录用户与 AI 的完整对话轮次。发送消息时，将当前用户消息推入数组；收到 AI 回复后，再将其推入。

在向阿里云百炼发送请求时，对于纯文本对话，直接使用 `chatMessages` 数组（即历史消息）构建请求体，让模型能够理解上下文：

```javascript
// 纯文本对话使用多轮
chatMessages.push({ role: 'user', content: content });
requestMessages = [...chatMessages];
```

##### 2. 思考模式切换功能实现

思考模式通过一个开关控件控制，开关状态绑定到全局变量 `isThinkingMode`：

```javascript
document.getElementById('thinkingModeToggle').addEventListener('change', function (e) {
    isThinkingMode = e.target.checked;
});
```

在发送请求时，判断当前是否为 `qwen-plus` 模型且开启了思考模式，如果是，则在请求体中添加相应的参数，并创建一个独立的 `thinking-content` 容器用于展示模型的思考过程：


```javascript
if (model === 'qwen-plus' && isThinkingMode) {
    thinkingContentDiv = document.createElement('div');
    thinkingContentDiv.className = 'thinking-content';
    aiMessageContent.appendChild(thinkingContentDiv);
}
```

流式响应过程中，会实时解析思考内容和正式回答内容，分别**渲染到不同的区域**，实现思考过程的可视化。

##### 3. 模型选择策略

根据用户输入是否包含图片，自动选择不同的模型，实现资源优化配置。

当检测到消息中包含图片时，自动切换到支持视觉识别的 `qwen3.5-plus` 模型，并将消息格式调整为多模态结构，同时该场景下只发送当前消息，不携带历史记录以节省 tokens。纯文本对话则使用 `qwen-plus` 模型，并携带完整的多轮对话历史。


```javascript
let model = 'qwen-plus';
const imageMatch = content.match(/!\[(.*?)\]\((data:image\/[^)]+)\)/);
const hasImage = !!imageMatch;

if (hasImage) {
    model = 'qwen3.5-plus';  // 多模态模型处理图片
    // 构建包含图片的多模态消息格式
    messageContent = [
        {
            type: 'image_url',
            image_url: { url: imageData }
        },
        {
            type: 'text',
            text: textContent
        }
    ];
} else {
    // 纯文本使用 qwen-plus 模型
    chatMessages.push({ role: 'user', content: content });
    requestMessages = [...chatMessages];
}
```

##### 4. 图片上传与预览

图片上传功能通过隐藏的 `<input type="file">` 元素实现，监听其 `change` 事件。用户选择图片后，使用 `FileReader` 将图片读取为 DataURL 格式：

```javascript
function handleFileUpload(event) {
    const file = event.target.files[0];
    if (file && file.type.startsWith('image/')) {
        const reader = new FileReader();
        reader.onload = function(e) {
            showImagePreview(e.target.result, file.name);
        };
        reader.readAsDataURL(file);
    }
}
```

`showImagePreview()` 函数会创建一个预览容器，包含图片缩略图、文件名和取消按钮。点击取消按钮可移除预览并清空存储的图片信息。发送消息时，将预览图片的 DataURL 嵌入到消息内容中，格式为 `![文件名](data:image/...)`，后续 AI 请求时能正确识别并处理图片。

#### 3.2 聊天页面渲染和持久化

##### 1. 流式响应与打字机效果实现

流式响应通过 `fetch` API 配合 `ReadableStream` 实现。发送请求时设置 `stream: true`，并创建 `AbortController` 用于中断生成。

在接收到流式数据时，逐行解析 SSE 格式的数据块。对于每个数据块，提取其中的文本片段并逐步拼接到 `fullResponse` 中，同时实时更新 DOM 元素的内容，实现逐字显示的打字机效果：


```javascript
// 核心流程
controller = new AbortController();
const response = await fetch(url, { signal: controller.signal });

// 逐行解析流式数据
const reader = response.body.getReader();
while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    // 解析数据块，提取文本内容
    // 逐字更新 aiMessageContent.innerHTML
}
```

同时，通过 `isStreaming` 标志控制 UI 状态：生成过程中发送按钮隐藏，显示停止按钮；生成完成或中断后恢复发送按钮。

##### 2. 聊天记录存储与刷新后自动渲染

聊天记录的持久化通过 `localStorage` 实现。在每次用户发送消息或接收到 AI 回复后，都会调用 `saveChatHistory()` 函数，将全局的 `messageHistory` 数组序列化为 JSON 字符串并存入本地存储。

页面初始化时，`loadChatHistory()` 会检查本地存储中是否存在历史记录。若存在，则将其解析回 `messageHistory` 数组，并通过 `restoreChatHistory()` 遍历每条消息，调用 `addMessage()` 重新渲染到页面上。同时，根据是否有历史记录决定显示欢迎区还是对话区：

```javascript
function loadChatHistory() {
    const savedHistory = localStorage.getItem('LINGXI_CHAT_HISTORY');
    if (savedHistory) {
        try {
            messageHistory = JSON.parse(savedHistory);
            if (messageHistory.length > 0) {
                // 隐藏欢迎区，显示对话区
                document.getElementById('welcomeSection').style.display = 'none';
                document.getElementById('chatSection').style.display = 'block';
                restoreChatHistory(messageHistory); // 重新渲染每条消息
            }
        } catch (e) {
            console.error('加载聊天记录失败:', e);
            messageHistory = [];
        }
    }
}
```

每次 AI 响应完成后，会将 AI 的回复内容也存入 `chatMessages` 中，为下一轮对话提供完整的上下文。这样，模型就能基于之前的所有对话内容做出连贯的回答。

##### 3. 智能滚动控制实现

在 AI 生成长内容时，需要实现智能滚动功能

**交互效果：**

- **自动滚动**：当用户未主动干预时，AI 生成的新内容会自动滚动到底部，始终展示最新消息。
- **暂停滚动**：当用户向上滚动浏览历史消息时，`isUserAtBottom` 变为 `false`，此时即使有新内容追加也不会自动滚动，避免干扰用户阅读。
- **恢复滚动**：当用户手动滚动回底部时，`isUserAtBottom` 恢复为 `true`，自动滚动功能重新激活，继续跟随新内容的生成。

定义一个全局变量 `isUserAtBottom` 用于追踪用户当前是否处于底部位置，并设置一个允许的误差阈值（例如 100px），避免因像素偏差导致状态频繁切换：

```javascript
let isUserAtBottom = true;  // 默认用户处于底部
const BOTTOM_TOLERANCE = 100;  // 允许的误差阈值
```

监听聊天区域的滚动事件，实时计算用户是否在底部：

```javascript
const chatMessages = document.getElementById('chatMessages');
chatMessages.addEventListener('scroll', function () {
    // 计算距离底部的距离
    const distanceToBottom = chatMessages.scrollHeight - chatMessages.scrollTop - chatMessages.clientHeight;
    // 更新用户位置状态，允许 100px 误差
    isUserAtBottom = distanceToBottom < BOTTOM_TOLERANCE;
});
```

实现 `scrollToBottom()` 函数，仅在用户处于底部时才执行自动滚动，在 AI 流式响应的过程中，每当新的内容追加到页面时，调用 `scrollToBottom()` 进行滚动控制。

```javascript
function scrollToBottom() {
    // 只有当用户在底部时才滚动
    if (isUserAtBottom) {
        const chatMessages = document.getElementById('chatMessages');
        chatMessages.scrollTop = chatMessages.scrollHeight;
    }
}
```

---

#### 3.3 UI和交互

##### 1. 停止/发送按钮过渡

在 AI 响应过程中，需要将发送按钮动态切换为停止按钮，响应结束后再恢复。这一交互通过 CSS 动画和 JavaScript 控制实现平滑过渡。

在 `sendToAI()` 函数中，首先创建停止按钮并设置初始样式（透明、缩小）。然后获取发送按钮元素，为其添加淡出动画效果：

```javascript
// 隐藏发送按钮，显示停止按钮
const sendBtn = document.getElementById('sendBtn');
sendBtn.style.opacity = '0';
sendBtn.style.transform = 'scale(0.8)';
sendBtn.style.transition = 'all 0.3s ease';
```

使用 `setTimeout` 延迟执行按钮替换操作，确保淡出动画完成后再切换：

```javascript
setTimeout(() => {
    sendBtn.style.display = 'none';        // 隐藏发送按钮
    inputContainer.appendChild(stopBtn);   // 添加停止按钮
    setTimeout(() => {
        stopBtn.style.opacity = '1';       // 停止按钮淡入
        stopBtn.style.transform = 'scale(1)';
    }, 50);
}, 300);
```

停止按钮绑定 `click` 事件，当用户点击时，设置 `isStreaming = false` 并调用 `controller.abort()` 中断 fetch 请求：

```javascript
stopBtn.addEventListener('click', function () {
    isStreaming = false;
    if (controller) {
        controller.abort();  // 中止流式请求
    }
});
```

响应完成后（无论正常完成还是被中断），通过 `finally` 块执行清理逻辑：移除停止按钮、恢复发送按钮的显示、重置样式，实现按钮的平滑切换。

##### 2. 浏览器前进 / 后退导航实现

为了支持浏览器的前进后退按钮，使用 `history.pushState()` 和 `popstate` 事件管理页面状态。

当用户从欢迎页切换到对话页时，调用 `switchToChatView()`，其中使用 `history.pushState()` 记录状态：

```javascript
function switchToChatView() {
    if (document.getElementById('welcomeSection').style.display !== 'none') {
        document.getElementById('welcomeSection').style.display = 'none';
        document.getElementById('chatSection').style.display = 'block';
        
        // 记录历史状态，保存当前页面类型和会话数据
        history.pushState({
            page: 'chat',
            messages: messageHistory,  // 保存消息历史
            sessionId: sessionId       // 保存会话ID
        }, '对话', '#chat');
    }
}
```

类似地，清除对话或点击返回欢迎页时，调用 `switchToWelcomeView()` 记录欢迎页状态：

```javascript
function switchToWelcomeView() {
    document.getElementById('welcomeSection').style.display = 'block';
    document.getElementById('chatSection').style.display = 'none';
    history.pushState({ page: 'welcome' }, '首页', '#welcome');
}
```

监听 `popstate` 事件处理用户点击前进/后退按钮：

```javascript
window.addEventListener('popstate', function (e) {
    if (e.state) {
        if (e.state.page === 'welcome') {
            // 恢复到欢迎页，清空聊天内容
            document.getElementById('welcomeSection').style.display = 'block';
            document.getElementById('chatSection').style.display = 'none';
            document.getElementById('chatMessages').innerHTML = '';
            messageHistory = [];
            sessionId = null;
        } else if (e.state.page === 'chat') {
            // 恢复到对话页，恢复消息历史
            document.getElementById('welcomeSection').style.display = 'none';
            document.getElementById('chatSection').style.display = 'block';
            if (e.state.messages && e.state.messages.length > 0) {
                messageHistory = e.state.messages;
                sessionId = e.state.sessionId || null;
                restoreChatHistory(messageHistory);  // 重新渲染历史消息
            }
        }
    }
});
```



通过这种方式，用户可以使用浏览器的前进后退按钮在不同页面状态间自由切换，且对话内容能够正确恢复。

##### 3. 主题切换功能

通过为 `body` 元素动态切换 CSS 类名实现，并将用户偏好持久化到本地存储。

首先定义两套 CSS 样式规则，分别对应 `light` 和 `dark` 两个类名。在 `setTheme()` 函数中更新 `body` 的 `className` 并保存到 `localStorage`：

```javascript
function setTheme(theme) {
    currentTheme = theme;
    localStorage.setItem('theme', theme);  // 持久化主题设置
    document.body.className = theme;       // 切换 body 类名
    
    // 更新主题切换按钮图标
    const themeToggle = document.getElementById('themeToggle');
    if (theme === 'dark') {
        themeToggle.innerHTML = '<i class="fas fa-sun"></i>';  // 暗色模式显示太阳图标
    } else {
        themeToggle.innerHTML = '<i class="fas fa-moon"></i>'; // 亮色模式显示月亮图标
    }
}
```

在页面初始化时，从 `localStorage` 读取保存的主题设置，若无则使用系统偏好或默认主题。监听主题切换按钮的点击事件，切换当前主题并调用 `setTheme()` 更新：

```javascript
document.getElementById('themeToggle').addEventListener('click', function () {
    const newTheme = currentTheme === 'light' ? 'dark' : 'light';
    setTheme(newTheme);
});
```

由于主题设置保存在本地存储中，刷新页面后能够自动恢复用户上次选择的主题模式。CSS 中通过 `.light` 和 `.dark` 类名分别定义不同的颜色变量，实现全局颜色样式的统一切换。

---

### 4. 遇到的主要问题和解决思路

#### 4.1 非流式响应导致体验卡顿

**问题描述：**
初始实现中，AI模型采用非流式响应模式，用户发送消息后页面会卡住等待，直到模型完整生成全部内容后才一次性显示在界面上。

**解决思路：**
将请求方式改为流式响应（Server-Sent Events），利用 Fetch API 的 `ReadableStream` 逐块读取数据。在发送请求时设置 `stream: true`，通过 `response.body.getReader()` 获取数据流，逐行解析 SSE 格式的数据块。每接收到一个数据块，立即提取其中的文本片段并追加到 AI 消息容器中，实现逐字显示的打字机效果。同时引入 `AbortController` 支持用户中断生成，进一步增强交互控制能力。

#### 4.2 图片与文字发送问题：配文在图片发送后丢失

**问题描述：**
用户上传图片并输入文字后点击发送，最终聊天记录中只显示了图片，配文内容丢失。这导致图文结合的提问无法完整传达给 AI，影响了多模态交互的完整性。

**解决思路：**
重构消息构建逻辑，在 `sendMessage()` 函数中**判断是否存在图片预览**。若有图片，则将图片的 DataURL 和用户输入的文字组合成一个完整的消息内容，格式为 `![文件名](data:image/...) + 换行 + 文字内容`。在渲染用户消息时，通过正则表达式解析图文混合内容，分别渲染图片组件和文本组件。同时在发送给 AI 时，根据是否包含图片自动切换至多模态模型（qwen3.5-plus），并将消息格式调整为 `[{ type: 'image_url' }, { type: 'text' }]` 的结构，确保图文信息完整传递。

#### 4.3 页面刷新后状态丢失

**问题描述：**
页面刷新后，聊天记录全部消失，页面只显示空白区域和输入框，缺乏视觉反馈。

**解决思路：**
利用 `localStorage` 实现聊天记录的**持久化存储**。每次用户发送消息或接收到 AI 回复时，将 `messageHistory` 数组序列化为 JSON 字符串存入本地存储。页面初始化时，在 `loadChatHistory()` 中检查本地存储是否存在历史记录，若有则解析并调用 `restoreChatHistory()` 重新渲染所有消息。同时根据是否有历史记录动态控制欢迎区和对话区的显示切换，确保刷新后页面状态与刷新前一致。

#### 4.4 Markdown渲染时机问题：内容生成完成后才渲染

**问题描述：**
AI 返回的 Markdown 内容在流式输出过程中以纯文本形式显示，只有全部内容生成完成后才调用 Markdown 解析器进行渲染。导致用户在生成过程中看到的是带有 Markdown 标记的原始文本（如 `# 标题`、`**加粗**`），破坏了阅读体验。

**解决思路：**
将 Markdown 渲染从“完成后一次性渲染”改为“实时增量渲染”。在流式响应的每个数据块到达时，将累积的 `fullResponse` 传递给 Markdown 解析器（如 `marked.js`），将解析后的 HTML 实时替换到消息容器中。为确保渲染性能，使用 `requestAnimationFrame` 控制渲染频率，避免频繁 DOM 操作导致卡顿。同时保留原始文本用于后续完整渲染，确保最终显示内容的准确性。

#### 4.5 自动滚动与用户操作冲突问题：滚动强制刷新导致页面抖动

**问题描述：**
初始实现中，每当 AI 生成新内容时都会强制滚动到底部，即使用户正在向上滚动浏览历史消息，页面也会被强制拉回底部，导致页面剧烈抖动，用户无法正常查看历史内容。

**解决思路：**
引入“智能滚动”机制。首先监听聊天区域的 `scroll` 事件，实时计算用户滚动位置与底部的距离，设置一个误差阈值（如 100px），根据距离判断用户是否处于底部，并将状态存储到 `isUserAtBottom` 变量中。修改 `scrollToBottom()` 函数，仅在 `isUserAtBottom === true` 时才执行滚动操作。这样，当用户主动向上滚动浏览历史时，自动滚动被暂时禁用；当用户滚动回底部时，自动滚动功能自动恢复，继续跟随新内容的生成，实现了流畅的交互体验。

#### 4.6 单一模型无法兼顾图文识别与响应速度

**问题描述：**
初始实现中统一使用 `qwen-plus` 模型处理所有请求。当用户上传图片时，模型只能识别图片的 Base64 编码数据，无法真正理解图片内容，导致图片问答功能失效。若改用 `qwen3.5-plus` 处理所有请求，虽然能够正确识别图片，但纯文字对话场景下响应速度明显变慢，影响用户体验。

**解决思路：**
采用混合模型策略，根据用户输入内容动态选择最合适的模型。在 `sendToAI()` 函数中，通过正则表达式检测消息内容是否包含图片DataURL。图片对话场景下不携带历史记录，从而避免因图片数据量大导致 token 消耗过高。

