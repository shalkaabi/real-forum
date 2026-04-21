const app = document.getElementById("app");
const notificationIconSvg = `<svg class="app-icon notification-icon" aria-hidden="true" viewBox="0 0 24 24"><path d="M15 17H9m9-1V11a6 6 0 0 0-12 0v5l-2 2h16l-2-2Z"></path><path d="M10 21h4"></path></svg>`;
const messageIconSvg = `<svg class="app-icon message-icon" aria-hidden="true" viewBox="0 0 24 24"><path d="M21 11.5a8.4 8.4 0 0 1-9 8.3 8.8 8.8 0 0 1-3.7-.8L3 20l1.4-4.3A8.1 8.1 0 0 1 3 11.5a8.4 8.4 0 0 1 9-8.3 8.4 8.4 0 0 1 9 8.3Z"></path></svg>`;
const likeIconSvg = `<svg class="reaction-icon" aria-hidden="true" viewBox="0 0 24 24"><path d="M7 10v10H4V10h3Z"></path><path d="M7 10l4.3-6.5c.5-.7 1.7-.4 1.7.5v4h5.2c1.2 0 2.1 1.1 1.8 2.3l-1.4 7.1A2 2 0 0 1 16.7 19H7"></path></svg>`;
const dislikeIconSvg = `<svg class="reaction-icon" aria-hidden="true" viewBox="0 0 24 24"><path d="M7 14V4H4v10h3Z"></path><path d="M7 14l4.3 6.5c.5.7 1.7.4 1.7-.5v-4h5.2c1.2 0 2.1-1.1 1.8-2.3l-1.4-7.1A2 2 0 0 0 16.7 5H7"></path></svg>`;
const MAX_POST_TITLE_LENGTH = 120;
const MAX_POST_CONTENT_LENGTH = 1200;

let currentUser = null, posts = [], categories = [], currentPost = null;
let selectedFeedCategory = "all", isCategoryPanelOpen = true, isMessagesPanelOpen = true, isNotificationsOpen = false;
let isPostComposerOpen = false;
let lastPhoneLayout = window.matchMedia("(max-width: 640px)").matches;
let postsRefreshTimer = null, categoriesRefreshTimer = null, notificationsRefreshTimer = null, chatUsersRefreshTimer = null;
let activeError = null, notifications = [], postReactionCounts = {}, commentReactionCounts = {};
let ws = null, chatUsers = [], selectedChatUserId = null, chatMessages = {}, chatOffsets = {}, chatHasMore = {}, chatLoading = {}, typingTimeouts = {}, typingThrottleByUser = {}, unreadChatCounts = {};
let suppressChatHistoryLoadUntil = 0;
let isLoggingOut = false;

function isGuest() {
  return !currentUser;
}

async function apiRequest(endpoint, method = "GET", body = null) {
  // fetch sends normal HTTP requests to the Go backend routes.
  // credentials: "include" makes the browser send the session cookie too.
  const options = { method, headers: { "Content-Type": "application/json" }, credentials: "include" };
  if (body) options.body = JSON.stringify(body);
  try {
    const response = await fetch(endpoint, options);
    const text = await response.text();
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    return { ok: response.ok, status: response.status, data, error: extractErrorMessage(data, response.status) };
  } catch {
    return { ok: false, status: 0, data: null, error: "Network error. Please check your connection and try again." };
  }
}

function extractErrorMessage(data, status) {
  if (data && typeof data === "object" && data.error) return data.error;
  if (typeof data === "string" && data.trim()) return data;
  if (status === 401) return "Your session expired. Please log in again.";
  if (status === 403) return "You do not have permission to do that.";
  if (status === 404) return "The requested resource could not be found.";
  if (status >= 500) return "The server hit an error. Please try again.";
  return "Something went wrong.";
}

function setError(message, title = "Something went wrong", kind = "error") { activeError = { title, message, kind }; renderActiveBanner(); }
function clearError() { activeError = null; renderActiveBanner(); }

function renderActiveBanner() {
  const host = document.getElementById("statusBanner");
  if (!host) return;
  if (!activeError) { host.innerHTML = ""; host.className = "status-banner-host"; return; }
  host.className = `status-banner-host ${activeError.kind}`;
  host.innerHTML = `<div class="status-banner ${activeError.kind}"><div><strong>${escapeHtml(activeError.title)}</strong><p>${escapeHtml(activeError.message)}</p></div><button class="btn btn-ghost btn-small" onclick="clearError()">Dismiss</button></div>`;
}

function renderFatalPage(title, message, actionLabel = "Back to login", action = "renderLogin()") {
  stopLiveSync();
  app.innerHTML = `<div class="auth-page"><div class="auth-card error-card"><div class="brand"><div><div class="brand-title forum-word">Forum</div><div class="brand-sub">We hit an issue loading the app.</div></div></div><h2 class="auth-title">${escapeHtml(title)}</h2><p>${escapeHtml(message)}</p><button class="btn btn-primary btn-block" onclick="${action}">${escapeHtml(actionLabel)}</button></div></div>`;
}

function goHome() {
  if (window.location.pathname !== "/") window.history.replaceState({}, "", "/");
  delete window.__FORUM_ERROR__;
  init();
}

function renderLogin() {
  clearError();
  app.innerHTML = `<div class="auth-page"><div class="auth-card"><div class="brand"><div><div class="brand-title forum-word">Forum</div><div class="brand-sub">Connect, discuss, and share ideas.</div></div></div><h2 class="auth-title">Sign in</h2><div id="statusBanner" class="status-banner-host"></div><div class="field"><label>Nickname or Email</label><input id="loginUser" class="input" placeholder="name@example.com"></div><div class="field"><label>Password</label><input id="loginPass" class="input" type="password" placeholder="Your password"></div><button class="btn btn-primary btn-block" onclick="login()">Login</button><button class="btn btn-ghost btn-block guest-button" onclick="continueAsGuest()">Continue as guest</button><p>Don't have an account? <a href="#" onclick="renderRegister(); return false;">Register</a></p></div></div>`;
}

function renderRegister() {
  clearError();
  app.innerHTML = `<div class="auth-page"><div class="auth-card"><div class="brand"><div><div class="brand-title forum-word">Forum</div><div class="brand-sub">Create your professional profile.</div></div></div><h2 class="auth-title">Create account</h2><div id="statusBanner" class="status-banner-host"></div><div class="field"><label>Nickname *</label><input id="nick" class="input" placeholder="fatima_yaser"></div><div class="field"><label>Age *</label><input id="age" class="input" type="number" min="13" max="120" placeholder="18"></div><div class="field"><label>Gender *</label><select id="gender" class="input"><option value="">Select...</option><option value="Male">Male</option><option value="Female">Female</option></select></div><div class="field"><label>First name *</label><input id="fname" class="input" placeholder="First name"></div><div class="field"><label>Last name *</label><input id="lname" class="input" placeholder="Last name"></div><div class="field"><label>Email *</label><input id="email" class="input" placeholder="name@example.com"></div><div class="field"><label>Password *</label><input id="pass" class="input" type="password" placeholder="Min 8 chars, uppercase, lowercase, number, special char"></div><div class="field"><label>Confirm password *</label><input id="passConfirm" class="input" type="password" placeholder="Write the same password again"></div><button class="btn btn-primary btn-block" onclick="register()">Register</button><p>Already have an account? <a href="#" onclick="renderLogin(); return false;">Sign in</a></p></div></div>`;
}

async function continueAsGuest() {
  currentUser = null;
  clearError();
  await renderForum();
}

function isValidNickname(nickname) {
  return /^[A-Za-z0-9][A-Za-z0-9._-]{2,19}$/.test(nickname) && !nickname.includes("@");
}

function getLayoutClasses() {
  const classes = ["layout"];
  if (isGuest()) classes.push("guest-layout");
  if (!isCategoryPanelOpen) classes.push("categories-collapsed");
  if (!isMessagesPanelOpen) classes.push("messages-collapsed");
  return classes;
}

function isPhoneLayout() {
  return window.matchMedia("(max-width: 640px)").matches;
}

function syncResponsiveState(force = false) {
  const phone = isPhoneLayout();
  isMessagesPanelOpen = true;
  isCategoryPanelOpen = true;
  lastPhoneLayout = phone;
}

function unreadNotificationsCount() { return notifications.filter((item) => !item.read).length; }

function formatNotification(notification) {
  if (notification.type === "message") return `${notification.actor} sent you a private message.`;
  if (notification.type === "comment") return `${notification.actor} commented on your post.`;
  const action = notification.type === "dislike" ? "disliked" : "liked";
  if (notification.comment_id) return `${notification.actor} ${action} your comment.`;
  return `${notification.actor} ${action} your post.`;
}

function renderNotifications() {
  const tray = document.getElementById("notificationsTray");
  const button = document.querySelector(".notification-btn");
  if (button) button.innerHTML = `${notificationIconSvg}${unreadNotificationsCount() ? `<span class="notification-badge">${unreadNotificationsCount()}</span>` : ""}`;
  if (!tray) return;
  tray.classList.toggle("open", isNotificationsOpen);
  if (!isNotificationsOpen) { tray.innerHTML = ""; return; }
  tray.innerHTML = !notifications.length
    ? `<div class="notifications-card"><div class="empty">No notifications yet.</div></div>`
    : `<div class="notifications-card">${notifications.map((n) => `<button class="notification-item ${n.read ? "" : "unread"}" onclick='handleNotificationClick(${JSON.stringify(n.id)})'><div class="notification-title">${escapeHtml(formatNotification(n))}</div><div class="notification-time">${escapeHtml(formatMessageTime(n.created_at))}</div></button>`).join("")}</div>`;
}

async function renderForum() {
  const categoriesResult = await loadCategories();
  if (!categoriesResult.ok) return handlePageError(categoriesResult, "Could not load categories.");
  syncResponsiveState(true);
  const guest = isGuest();
  if (guest) isPostComposerOpen = false;
  const navActions = guest
    ? `<button class="btn btn-ghost" onclick="renderLogin()">Sign in</button><button class="btn btn-primary" onclick="renderRegister()">Register</button>`
    : `<button class="btn btn-ghost notification-btn icon-btn" aria-label="Notifications" onclick="toggleNotifications()">${notificationIconSvg}</button><div class="user-chip"><img class="user-chip-avatar" src="/profile.png" alt="">Welcome, ${escapeHtml(currentUser.nickname || "User")}</div><button class="btn btn-logout" onclick="logout()">Logout</button>`;
  const composerArea = guest
    ? `<div id="postComposerArea"><div class="guest-notice"><strong>Browsing as guest</strong><p>Sign in to create posts, comment, react, use notifications, or send messages.</p></div></div>`
    : `<div id="postComposerArea"><div class="composer-header"><div><h2>Start a Post</h2><p>Share updates, questions, or ideas with the community.</p></div><button id="postComposerToggle" class="btn btn-primary btn-small composer-toggle" onclick="openPostComposer()">Start a Post</button></div><div id="postComposerForm" class="composer-wrap" ${isPostComposerOpen ? "" : "hidden"}><div class="composer"><select id="postCategory" class="input"><option value="">Select Category</option>${categories.map((c) => `<option value="${escapeHtml(c.name)}">${escapeHtml(c.name)}</option>`).join("")}</select><input id="postTitle" class="input" maxlength="${MAX_POST_TITLE_LENGTH}" placeholder="Post Title"><textarea id="postContent" class="input textarea" maxlength="${MAX_POST_CONTENT_LENGTH}" placeholder="Write something thoughtful..."></textarea><div class="input-hint">Post limit: ${MAX_POST_TITLE_LENGTH} characters for title, ${MAX_POST_CONTENT_LENGTH} for content.</div><div class="composer-actions"><button class="btn btn-primary" onclick="createPost()">Publish</button><button class="btn btn-ghost" onclick="closePostComposer()">Cancel</button></div></div></div></div>`;
  const messagesPanel = guest
    ? ""
    : `<aside id="messagesPanel" class="panel chat-panel ${isMessagesPanelOpen ? "" : "collapsed"}"><div class="panel-header"><div><h2>Messages</h2><div class="muted">Private conversations</div></div><button class="btn btn-ghost messages-toggle-btn icon-btn" aria-expanded="${isMessagesPanelOpen}" aria-label="Messages" onclick="toggleMessagesPanel()">${messageIconSvg}</button></div><div class="chat-shell"><div class="chat-sidebar" id="chatSidebar"></div><div class="chat-window" id="chatWindow"></div></div></aside>`;

  app.innerHTML = `<header class="topbar"><nav class="nav"><div class="brand-inline"><span class="forum-word">Forum</span></div><div class="nav-actions">${navActions}</div></nav><div id="notificationsTray" class="notifications-tray ${isNotificationsOpen ? "open" : ""}"></div></header><main id="forumLayout" class="${getLayoutClasses().join(" ")}"><aside id="categoryPanel" class="panel category-panel-wrap ${isCategoryPanelOpen ? "" : "collapsed"}"><div class="panel-header"><div><h2>Categories</h2><div class="muted">Filter community posts</div></div><button class="btn btn-ghost category-toggle-btn" aria-expanded="${isCategoryPanelOpen}" onclick="toggleCategoryPanel()"><span class="filter-icon" aria-hidden="true"><span></span><span></span><span></span></span></button></div><div id="categoryFilters" class="category-filters"></div></aside><section class="panel forum-panel"><div class="forum-content"><div id="statusBanner" class="status-banner-host"></div>${composerArea}<div class="feed-scroll"><div class="panel-header feed-header"><div><h2>${currentPost ? "Post Details" : "Community Feed"}</h2><div class="muted">${currentPost ? "Read the discussion and join in." : "Latest discussions from your network."}</div></div></div><div id="feed" class="feed"></div></div></div></section>${messagesPanel}</main>`;

  renderActiveBanner();
  renderCategoryFilters();
  renderNotifications();

  const postsResult = await loadPosts();
  if (!postsResult.ok) return handlePageError(postsResult, "Could not load posts.");
  if (currentPost) currentPost = posts.find((post) => post.id === currentPost.id) || null;
  renderFeed(true);
  if (!guest) {
    connectWebSocket();
    const chatUsersResult = await loadChatUsers();
    if (!chatUsersResult.ok) setError(chatUsersResult.error, "Chat unavailable");
    const notificationsResult = await loadNotifications();
    if (!notificationsResult.ok) setError(notificationsResult.error, "Notifications unavailable");
    startLiveSync();
  }
}

function handlePageError(result, fallbackMessage) {
  if (result.status === 401) {
    currentUser = null;
    return renderFatalPage("Session expired", result.error || fallbackMessage);
  }
  renderFatalPage("Unable to load forum", result.error || fallbackMessage, "Try again", "init()");
}

function stopLiveSync() {
  if (postsRefreshTimer) clearInterval(postsRefreshTimer);
  if (categoriesRefreshTimer) clearInterval(categoriesRefreshTimer);
  if (notificationsRefreshTimer) clearInterval(notificationsRefreshTimer);
  if (chatUsersRefreshTimer) clearInterval(chatUsersRefreshTimer);
  postsRefreshTimer = categoriesRefreshTimer = notificationsRefreshTimer = chatUsersRefreshTimer = null;
}

function startLiveSync() {
  stopLiveSync();
  postsRefreshTimer = setInterval(refreshPostsLive, 5000);
  categoriesRefreshTimer = setInterval(refreshCategoriesLive, 15000);
  notificationsRefreshTimer = setInterval(loadNotifications, 7000);
  chatUsersRefreshTimer = setInterval(loadChatUsers, 5000);
}

async function register() {
  clearError();
  const password = document.getElementById("pass").value;
  const passwordConfirm = document.getElementById("passConfirm").value;
  const user = {
    nickname: document.getElementById("nick").value.trim(),
    email: document.getElementById("email").value.trim(),
    password,
    first_name: document.getElementById("fname").value.trim(),
    last_name: document.getElementById("lname").value.trim(),
    age: parseInt(document.getElementById("age").value, 10),
    gender: document.getElementById("gender").value,
  };
  if (!user.nickname || !user.email || !user.password || !user.first_name || !user.last_name || !user.gender || !Number.isFinite(user.age)) {
    return setError("Please complete every required registration field.", "Missing information", "warning");
  }
  if (!passwordConfirm) {
    return setError("Please confirm your password.", "Missing information", "warning");
  }
  if (user.password !== passwordConfirm) {
    return setError("The two passwords do not match. Please write the same password in both fields.", "Password mismatch", "warning");
  }
  if (!isValidNickname(user.nickname)) {
    return setError("Use 3-20 characters: letters, numbers, dot, dash, or underscore. Emails are not allowed as nicknames.", "Invalid nickname", "warning");
  }
  const result = await apiRequest("/register", "POST", user);
  if (!result.ok) return setError(result.error, "Registration failed");
  renderLogin();
  setError("Registration successful. You can sign in now.", "Account created", "success");
}

async function login() {
  clearError();
  const identifier = document.getElementById("loginUser").value.trim();
  const password = document.getElementById("loginPass").value;
  if (!identifier || !password) return setError("Please enter your nickname or email and password.", "Missing credentials", "warning");
  const result = await apiRequest("/login", "POST", { identifier, password });
  if (!result.ok) return setError(result.error, "Login failed");
  const profileResult = await apiRequest("/profile", "GET");
  if (!profileResult.ok) return handlePageError(profileResult, "We could not load your profile after login.");
  currentUser = profileResult.data;
  clearError();
  await renderForum();
}

async function logout() {
  isLoggingOut = true;
  if (ws) { ws.close(); ws = null; }
  stopLiveSync();
  await apiRequest("/logout", "POST");
  currentUser = null; posts = []; currentPost = null; notifications = [];
  selectedChatUserId = null;
  unreadChatCounts = {};
  isNotificationsOpen = false;
  isPostComposerOpen = false;
  chatUsers = []; chatMessages = {}; chatOffsets = {}; chatHasMore = {}; chatLoading = {}; typingTimeouts = {}; typingThrottleByUser = {};
  clearError();
  await renderForum();
  isLoggingOut = false;
}

async function loadCategories() {
  const result = await apiRequest("/categories", "GET");
  if (result.ok && Array.isArray(result.data)) categories = [...result.data];
  return result;
}

async function loadPosts() {
  const result = await apiRequest("/posts", "GET");
  if (!result.ok) return result;
  posts = Array.isArray(result.data) ? result.data : [];
  await Promise.all(posts.map((post) => loadPostReactionCount(post.id)));
  return result;
}

async function refreshPostsLive() { if (currentUser) { const result = await loadPosts(); if (result.ok && !currentPost) renderFeed(); } }
async function refreshCategoriesLive() { if (currentUser) { const result = await loadCategories(); if (result.ok) renderCategoryFilters(); } }

async function loadNotifications() {
  const result = await apiRequest("/notifications", "GET");
  if (result.ok && Array.isArray(result.data)) { notifications = result.data; renderNotifications(); }
  return result;
}

function toggleNotifications() { isNotificationsOpen = !isNotificationsOpen; renderNotifications(); }

async function markNotificationRead(id) {
  const result = await apiRequest(`/notifications/read?id=${encodeURIComponent(id)}`, "POST");
  if (!result.ok) return setError(result.error, "Notification update failed");
  notifications = notifications.map((item) => item.id === id ? { ...item, read: true } : item);
  renderNotifications();
}

async function handleNotificationClick(id) {
  const notification = notifications.find((item) => item.id === id);
  await markNotificationRead(id);
  if (notification?.type === "message" && notification.actor_id) {
    isNotificationsOpen = false;
    renderNotifications();
    await openChat(notification.actor_id);
  }
}

function renderCategoryFilters() {
  const container = document.getElementById("categoryFilters");
  if (!container) return;
  const options = [{ key: "all", label: "All Categories" }, ...categories.map((c) => ({ key: c.name, label: c.name }))];
  container.innerHTML = `<select class="input category-filter-select" onchange="setFeedCategory(this.value)">${options.map((opt) => `<option value="${escapeHtml(opt.key)}" ${selectedFeedCategory.toLowerCase() === opt.key.toLowerCase() ? "selected" : ""}>${escapeHtml(opt.label)}</option>`).join("")}</select><div class="category-filter-buttons">${options.map((opt) => `<button class="category-filter-btn ${selectedFeedCategory.toLowerCase() === opt.key.toLowerCase() ? "active" : ""}" onclick='setFeedCategory(${JSON.stringify(opt.key)})'>${escapeHtml(opt.label)}</button>`).join("")}</div>`;
}

function setFeedCategory(categoryName) {
  selectedFeedCategory = (categoryName || "all").toLowerCase();
  currentPost = null;
  isPostComposerOpen = false;
  renderCategoryFilters();
  togglePostComposer(true);
  renderFeed(true);
}

function renderReactionButton(kind, count, action) {
  const icon = kind === "like" ? likeIconSvg : dislikeIconSvg;
  if (isGuest()) return `<button class="reaction-btn" aria-label="${kind}" onclick="requireLogin('react')">${icon}<span>${count || 0}</span></button>`;
  return `<button class="reaction-btn" aria-label="${kind}" onclick="${action}">${icon}<span>${count || 0}</span></button>`;
}

function requireLogin(action) {
  const labels = {
    post: "Sign in to create posts.",
    comment: "Sign in to comment.",
    react: "Sign in to react.",
    message: "Sign in to send messages.",
  };
  setError(labels[action] || "Sign in to use this feature.", "Login required", "warning");
}

function updateLayoutVisibility() {
  const layout = document.getElementById("forumLayout");
  const categoryPanel = document.getElementById("categoryPanel");
  const messagesPanel = document.getElementById("messagesPanel");
  if (!layout || !categoryPanel) return;
  layout.className = getLayoutClasses().join(" ");
  categoryPanel.classList.toggle("collapsed", !isCategoryPanelOpen);
  if (messagesPanel) messagesPanel.classList.toggle("collapsed", !isMessagesPanelOpen);
  const categoryToggle = categoryPanel.querySelector(".category-toggle-btn");
  const messagesToggle = messagesPanel ? messagesPanel.querySelector(".messages-toggle-btn") : null;
  if (categoryToggle) categoryToggle.setAttribute("aria-expanded", isCategoryPanelOpen);
  if (messagesToggle) messagesToggle.setAttribute("aria-expanded", isMessagesPanelOpen);
}

function toggleCategoryPanel() { isCategoryPanelOpen = true; updateLayoutVisibility(); }
function toggleMessagesPanel() {
  isMessagesPanelOpen = isPhoneLayout() ? !isMessagesPanelOpen : true;
  updateLayoutVisibility();
  if (isMessagesPanelOpen && isPhoneLayout()) {
    scrollMessagesPanelIntoView();
  }
}

function scrollMessagesPanelIntoView() {
  requestAnimationFrame(() => {
    const messagesPanel = document.getElementById("messagesPanel");
    if (!messagesPanel) return;
    messagesPanel.scrollIntoView({ behavior: "smooth", block: "end" });
    scrollChatToBottom();
  });
}

function getFilteredPosts() {
  if (selectedFeedCategory === "all") return posts;
  return posts.filter((post) => !Array.isArray(post.categories) || !post.categories.length
    ? selectedFeedCategory === "general"
    : post.categories.some((category) => (category || "").toLowerCase() === selectedFeedCategory));
}

function renderFeed(scrollToTop = false) {
  const feed = document.getElementById("feed");
  if (!feed) return;
  if (currentPost) return viewPost(currentPost.id, true);
  togglePostComposer(true);
  const filteredPosts = getFilteredPosts();
  if (!filteredPosts.length) return void (feed.innerHTML = `<div class="empty">No posts found for ${escapeHtml(selectedFeedCategory === "all" ? "all categories" : selectedFeedCategory)}.</div>`);
  feed.innerHTML = filteredPosts.map((post) => {
    const counts = postReactionCounts[post.id] || { likes: 0, dislikes: 0 };
    return `<div class="card post-card"><div class="post-head"><span class="chip">${escapeHtml((post.categories && post.categories.join(", ")) || "General")}</span><span class="meta">by ${escapeHtml(post.author || "Unknown")}</span></div><h3>${escapeHtml(post.title)}</h3><p class="post-body">${escapeHtml(post.content)}</p><div class="reaction-row">${renderReactionButton("like", counts.likes, `reactToPost('${post.id}', 'like')`)}${renderReactionButton("dislike", counts.dislikes, `reactToPost('${post.id}', 'dislike')`)}</div><div class="post-actions split-actions"><button class="btn btn-ghost" onclick="viewPost('${post.id}')">View Comments</button>${post.user_id === currentUser?.id ? `<button class="btn btn-ghost" onclick="deletePost('${post.id}')">Delete</button>` : ""}</div></div>`;
  }).join("");
  const feedScroll = document.querySelector(".feed-scroll");
  if (scrollToTop && feedScroll) feedScroll.scrollTop = 0;
}

async function createPost() {
  clearError();
  if (isGuest()) return requireLogin("post");
  const title = document.getElementById("postTitle").value.trim();
  const content = document.getElementById("postContent").value.trim();
  const category = document.getElementById("postCategory").value;
  if (!title || !content) return setError("Please enter a title and content before publishing.", "Post incomplete", "warning");
  if (title.length > MAX_POST_TITLE_LENGTH) return setError(`Post title must be ${MAX_POST_TITLE_LENGTH} characters or fewer.`, "Post too long", "warning");
  if (content.length > MAX_POST_CONTENT_LENGTH) return setError(`Post content must be ${MAX_POST_CONTENT_LENGTH} characters or fewer.`, "Post too long", "warning");
  const result = await apiRequest("/posts", "POST", { title, content, categories: category ? [category] : [] });
  if (!result.ok) return setError(result.error, "Could not create post");
  document.getElementById("postTitle").value = "";
  document.getElementById("postContent").value = "";
  document.getElementById("postCategory").value = "";
  isPostComposerOpen = false;
  togglePostComposer(true);
  clearError();
  await loadPosts();
  renderFeed(true);
}

async function deletePost(postId) {
  if (!confirm("Are you sure you want to delete this post?")) return;
  const result = await apiRequest(`/posts/${encodeURIComponent(postId)}`, "DELETE");
  if (!result.ok) return setError(result.error, "Could not delete post");
  if (currentPost && currentPost.id === postId) currentPost = null;
  await loadPosts();
  renderFeed(true);
}

async function reactToPost(postId, reaction) {
  clearError();
  if (isGuest()) return requireLogin("react");
  const result = await apiRequest("/reactions", "POST", { post_id: postId, reaction });
  if (!result.ok) return setError(result.error, "Could not react to post");
  await loadPostReactionCount(postId);
  await loadNotifications();
  renderFeed();
}

async function loadPostReactionCount(postId) {
  const result = await apiRequest(`/posts/${encodeURIComponent(postId)}/reactions`, "GET");
  if (result.ok && result.data) postReactionCounts[postId] = result.data;
}

async function loadCommentReactionCount(commentId) {
  const result = await apiRequest(`/comments/${encodeURIComponent(commentId)}/reactions`, "GET");
  if (result.ok && result.data) commentReactionCounts[commentId] = result.data;
}

async function viewPost(postId, skipReload = false) {
  if (!skipReload) currentPost = posts.find((post) => post.id === postId) || null;
  if (!currentPost) return setError("We could not find that post.", "Post unavailable");
  togglePostComposer(false);
  const result = await apiRequest(`/comments/${encodeURIComponent(postId)}`, "GET");
  if (!result.ok) return setError(result.error, "Could not load comments");
  const comments = Array.isArray(result.data) ? result.data : [];
  await Promise.all(comments.map((comment) => loadCommentReactionCount(comment.id)));
  const feed = document.getElementById("feed");
  if (!feed) return;
  const counts = postReactionCounts[currentPost.id] || { likes: 0, dislikes: 0 };
  const commentComposer = isGuest()
    ? `<div class="guest-action-box">Sign in to add a comment.</div><div class="post-actions"><button class="btn btn-primary" onclick="renderLogin()">Sign in</button></div>`
    : `<div class="field"><label>Add a comment</label><textarea id="commentInput" class="input textarea" placeholder="Write a comment..."></textarea></div><div class="post-actions"><button class="btn btn-primary" onclick="addComment('${postId}')">Comment</button></div>`;
  feed.innerHTML = `<div class="card post-card"><div class="post-head"><span class="chip">${escapeHtml((currentPost.categories && currentPost.categories.join(", ")) || "General")}</span><span class="meta">by ${escapeHtml(currentPost.author || "Unknown")}</span></div><h3>${escapeHtml(currentPost.title)}</h3><p class="post-body">${escapeHtml(currentPost.content)}</p><div class="reaction-row">${renderReactionButton("like", counts.likes, `reactToPost('${currentPost.id}', 'like')`)}${renderReactionButton("dislike", counts.dislikes, `reactToPost('${currentPost.id}', 'dislike')`)}</div><div class="post-actions"><button class="btn btn-ghost" onclick="backToFeed()">Back to Feed</button></div></div><div class="card"><h3>Comments</h3><div class="comments-stack">${comments.length ? comments.map(renderCommentCard).join("") : `<div class="empty">No comments yet.</div>`}</div>${commentComposer}</div>`;
}

function togglePostComposer(show) {
  const area = document.getElementById("postComposerArea");
  const form = document.getElementById("postComposerForm");
  const button = document.getElementById("postComposerToggle");
  const feedScroll = document.querySelector(".feed-scroll");
  if (area) area.hidden = !show;
  if (form) form.hidden = !isPostComposerOpen || !show;
  if (button) button.hidden = isPostComposerOpen || !show;
  if (feedScroll) feedScroll.hidden = show && isPostComposerOpen;
}

function openPostComposer() {
  if (isGuest()) return requireLogin("post");
  isPostComposerOpen = true;
  togglePostComposer(true);
}

function closePostComposer() {
  isPostComposerOpen = false;
  togglePostComposer(true);
}

function backToFeed() { currentPost = null; togglePostComposer(true); renderFeed(true); }

function renderCommentCard(comment) {
  const counts = commentReactionCounts[comment.id] || { likes: 0, dislikes: 0 };
  return `<div class="message comment-card"><div class="comment-meta-row"><strong>${escapeHtml(comment.author || "Unknown")}</strong><span class="meta">${escapeHtml(formatMessageTime(comment.created_at))}</span></div><div class="comment-body">${escapeHtml(comment.content)}</div><div class="comment-actions reaction-row">${renderReactionButton("like", counts.likes, `reactToComment('${comment.id}', 'like')`)}${renderReactionButton("dislike", counts.dislikes, `reactToComment('${comment.id}', 'dislike')`)}</div></div>`;
}

async function addComment(postId) {
  clearError();
  if (isGuest()) return requireLogin("comment");
  const input = document.getElementById("commentInput");
  const content = input ? input.value.trim() : "";
  if (!content) return setError("Please enter a comment before posting.", "Comment empty", "warning");
  const result = await apiRequest("/comments/", "POST", { post_id: postId, content });
  if (!result.ok) return setError(result.error, "Could not add comment");
  clearError();
  await loadNotifications();
  await viewPost(postId);
}

async function reactToComment(commentId, reaction) {
  clearError();
  if (isGuest()) return requireLogin("react");
  const result = await apiRequest(`/comments/${encodeURIComponent(commentId)}/react`, "POST", { reaction });
  if (!result.ok) return setError(result.error, "Could not react to comment");
  await loadCommentReactionCount(commentId);
  if (currentPost) {
    await loadNotifications();
    await viewPost(currentPost.id, true);
  }
}

function connectWebSocket() {
  if (ws && ws.readyState === WebSocket.OPEN) return;
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  // This opens the browser side of the real-time connection to backend /ws.
  // The session cookie is sent automatically with the WebSocket handshake.
  ws = new WebSocket(`${protocol}//${window.location.host}/ws`);
  ws.onmessage = (event) => { try { handleWebSocketMessage(JSON.parse(event.data)); } catch { setError("We received an invalid realtime event.", "Realtime issue"); } };
  ws.onclose = () => { if (currentUser) setTimeout(() => connectWebSocket(), 3000); };
  ws.onerror = () => {
    if (!currentUser || isLoggingOut) return;
    setError("Realtime chat connection is unstable. We will keep trying to reconnect.", "Chat connection", "warning");
  };
}

function handleWebSocketMessage(data) {
  // The backend sends different event types through the same WebSocket.
  // This dispatcher sends each event to the correct UI update function.
  if (data.type === "typing") return handleTypingEvent(data.sender_id, data.sender_nickname);
  if (data.type === "presence") return handlePresenceEvent(data);
  if (data.type === "notification") return handleNotificationEvent(data.notification);
  if (data.type === "comment_created") return handleCommentCreatedEvent(data);
  if (data.type === "comment_reaction_updated") return handleCommentReactionUpdatedEvent(data);
  if (data.type === "post_reaction_updated") return handlePostReactionUpdatedEvent(data);
  if (data.type === "post_created") return handlePostCreatedEvent(data);
  if (data.type === "post_deleted") return handlePostDeletedEvent(data);
  if (data.type === "message") return handleIncomingMessage(data);
  if (data.type === "message_sent") return handleSentMessage(data);
  if (data.type === "message_error") return setError(data.message || "Message could not be sent.", "Chat unavailable", "warning");
}

function handleIncomingMessage(data) {
  if (!data.sender_id) return;
  mergeChatMessage(data.sender_id, {
    id: data.id,
    sender_id: data.sender_id,
    sender_nickname: data.sender_nickname || "Unknown",
    receiver_id: currentUser?.id,
    content: data.content || "",
    created_at: data.created_at || new Date().toISOString(),
  });
  updateChatUserPreview(data.sender_id, data.content || "", data.created_at || new Date().toISOString());
  if (selectedChatUserId !== data.sender_id) unreadChatCounts[data.sender_id] = (unreadChatCounts[data.sender_id] || 0) + 1;
  renderChatSidebar();
  if (selectedChatUserId === data.sender_id) { renderChatWindow(); scrollChatToBottom(); }
}

function handleSentMessage(data) {
  const receiverId = data.receiver_id;
  if (!receiverId) return;
  mergeChatMessage(receiverId, {
    id: data.id,
    client_message_id: data.client_message_id,
    sender_id: currentUser.id,
    sender_nickname: currentUser.nickname,
    receiver_id: receiverId,
    content: data.content || "",
    created_at: data.created_at || new Date().toISOString(),
  });
  updateChatUserPreview(receiverId, data.content || "", data.created_at || new Date().toISOString());
  renderChatSidebar();
  if (selectedChatUserId === receiverId) { renderChatWindow(); scrollChatToBottom(); }
}

function makeClientMessageId() {
  if (window.crypto?.randomUUID) return window.crypto.randomUUID();
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`;
}

function mergeChatMessage(userId, message) {
  if (!userId || !message) return;
  if (!chatMessages[userId]) chatMessages[userId] = [];
  const messages = chatMessages[userId];
  const byClientId = message.client_message_id
    ? messages.findIndex((item) => item.client_message_id === message.client_message_id)
    : -1;
  const byId = message.id ? messages.findIndex((item) => item.id === message.id) : -1;
  const index = byClientId >= 0 ? byClientId : byId;
  if (index >= 0) {
    messages[index] = { ...messages[index], ...message, pending: !!message.pending };
  } else {
    messages.push({ ...message, pending: !!message.pending });
  }
  messages.sort((a, b) => new Date(a.created_at || 0) - new Date(b.created_at || 0));
}

function handlePresenceEvent(data) {
  chatUsers = chatUsers.map((user) => user.user_id === data.user_id ? { ...user, online: !!data.online } : user);
  renderChatSidebar();
  renderChatWindow();
}

function handleNotificationEvent(notification) {
  if (!notification) return;
  notifications = [notification, ...notifications.filter((item) => item.id !== notification.id)];
  renderNotifications();
}

function handleCommentCreatedEvent(data) {
  if (!data?.comment || data.post_id !== currentPost?.id) return;
  loadCommentReactionCount(data.comment.id).then(() => viewPost(currentPost.id, true));
}

function handleCommentReactionUpdatedEvent(data) {
  if (!data?.comment_id) return;
  commentReactionCounts[data.comment_id] = { comment_id: data.comment_id, likes: data.likes || 0, dislikes: data.dislikes || 0 };
  if (currentPost?.id === data.post_id) viewPost(currentPost.id, true);
}

function handlePostReactionUpdatedEvent(data) {
  if (!data?.post_id) return;
  postReactionCounts[data.post_id] = { post_id: data.post_id, likes: data.likes || 0, dislikes: data.dislikes || 0 };
  renderFeed();
}

async function handlePostCreatedEvent(data) {
  if (data?.post && !posts.some((post) => post.id === data.post.id)) {
    posts = [data.post, ...posts];
    await loadPostReactionCount(data.post.id);
    renderFeed();
    return;
  }
  const result = await loadPosts();
  if (result.ok) renderFeed();
}

async function handlePostDeletedEvent(data) {
  if (!data?.post_id) return;
  posts = posts.filter((post) => post.id !== data.post_id);
  delete postReactionCounts[data.post_id];
  if (currentPost?.id === data.post_id) currentPost = null;
  renderFeed(true);
}

function handleTypingEvent(senderId, senderNickname = "") {
  if (!senderId) return;
  if (senderNickname) {
    chatUsers = chatUsers.map((user) => user.user_id === senderId ? { ...user, nickname: senderNickname } : user);
  }
  if (typingTimeouts[senderId]) clearTimeout(typingTimeouts[senderId]);
  typingTimeouts[senderId] = setTimeout(() => { delete typingTimeouts[senderId]; if (selectedChatUserId === senderId) renderChatWindow(); }, 700);
  if (selectedChatUserId === senderId) renderChatWindow();
}

async function loadChatUsers() {
  const result = await apiRequest("/chat/users", "GET");
  if (result.ok && Array.isArray(result.data)) {
    const selectedUser = selectedChatUserId ? chatUsers.find((user) => user.user_id === selectedChatUserId) : null;
    chatUsers = result.data;
    if (selectedUser && !chatUsers.some((user) => user.user_id === selectedChatUserId)) {
      chatUsers.push(selectedUser);
      sortChatUsers();
    }
    renderChatSidebar();
  }
  return result;
}

function sortChatUsers() {
  chatUsers.sort((a, b) => {
    const aHasMessage = !!a.last_message_at;
    const bHasMessage = !!b.last_message_at;
    if (aHasMessage && bHasMessage) {
      if (a.last_message_at === b.last_message_at) return (a.nickname || "").localeCompare(b.nickname || "", undefined, { sensitivity: "base" });
      return a.last_message_at > b.last_message_at ? -1 : 1;
    }
    if (aHasMessage !== bHasMessage) return aHasMessage ? -1 : 1;
    return (a.nickname || "").localeCompare(b.nickname || "", undefined, { sensitivity: "base" });
  });
}

function updateChatUserPreview(userId, lastMessage, lastMessageAt) {
  chatUsers = chatUsers.map((user) => user.user_id === userId
    ? { ...user, last_message: lastMessage, last_message_at: lastMessageAt }
    : user);
  sortChatUsers();
}

function renderChatSidebar() {
  const sidebar = document.getElementById("chatSidebar");
  if (!sidebar) return;
  if (!chatUsers.length) return void (sidebar.innerHTML = `<div class="empty">No users found.</div>`);
  const options = `<select class="input chat-user-select" onchange="if (this.value) openChat(this.value)"><option value="">Select a user</option>${chatUsers.map((user) => `<option value="${escapeHtml(user.user_id)}" ${selectedChatUserId === user.user_id ? "selected" : ""}>${escapeHtml(user.nickname)} - ${user.online ? "Online" : "Offline"}</option>`).join("")}</select>`;
  const list = chatUsers.map((user) => {
    const unread = unreadChatCounts[user.user_id] || 0;
    const preview = user.last_message
      ? escapeHtml(user.last_message)
      : (user.online ? `<span class="chat-user-placeholder"><span class="start-chat-icon" aria-hidden="true"></span><span class="start-chat-text">Start chatting</span></span>` : "No messages yet");
    return `<button class="chat-user ${selectedChatUserId === user.user_id ? "active" : ""} ${unread ? "has-unread" : ""} ${user.online ? "" : "offline"}" onclick="openChat('${user.user_id}')"><div class="chat-user-top"><span class="chat-user-name">${escapeHtml(user.nickname)}</span><div class="chat-user-top-right">${unread ? `<span class="chat-unread-badge">+${unread}</span>` : ""}<span class="chat-user-status ${user.online ? "online" : "offline"}">${user.online ? "Online" : "Offline"}</span></div></div><div class="chat-user-preview">${preview}</div></button>`;
  }).join("");
  sidebar.innerHTML = `${options}<div class="chat-user-list">${list}</div>`;
  keepActiveChatUserVisible();
}

function keepActiveChatUserVisible() {
  if (!selectedChatUserId || !isPhoneLayout()) return;
  requestAnimationFrame(() => {
    const activeUser = document.querySelector(".chat-user.active");
    if (activeUser) activeUser.scrollIntoView({ behavior: "auto", block: "nearest", inline: "nearest" });
  });
}

function showOfflineChatNotice(userId) {
  const user = chatUsers.find((item) => item.user_id === userId);
  const nickname = user?.nickname || "That user";
  setError(`${nickname || "That user"} is offline. You can chat when they are online.`, "User offline", "warning");
}

async function openChat(userId) {
  const user = chatUsers.find((item) => item.user_id === userId);
  if (!user) return;
  if (selectedChatUserId === userId && chatMessages[userId]) {
    isMessagesPanelOpen = true;
    unreadChatCounts[userId] = 0;
    updateLayoutVisibility();
    renderChatSidebar();
    renderChatWindow();
    if (isPhoneLayout()) scrollChatWindowIntoView();
    return;
  }
  selectedChatUserId = userId;
  isMessagesPanelOpen = true;
  unreadChatCounts[userId] = 0;
  chatMessages[userId] = [];
  chatOffsets[userId] = 0;
  chatHasMore[userId] = true;
  updateLayoutVisibility();
  renderChatSidebar();
  renderChatWindow();
  await loadChatHistory(userId, true);
  if (isPhoneLayout()) scrollChatWindowIntoView();
}

function scrollChatWindowIntoView() {
  requestAnimationFrame(() => {
    const chatWindow = document.getElementById("chatWindow");
    if (!chatWindow) return;
    chatWindow.scrollIntoView({ behavior: "smooth", block: "start" });
    scrollChatToBottom();
  });
}

async function loadChatHistory(userId, reset = false) {
  if (!userId || chatLoading[userId]) return;
  if (!reset && chatHasMore[userId] === false) return;
  chatLoading[userId] = true;
  const offset = reset ? 0 : (chatMessages[userId] || []).filter((message) => message.id).length;
  const result = await apiRequest(`/messages?user_id=${encodeURIComponent(userId)}&limit=10&offset=${offset}`, "GET");
  chatLoading[userId] = false;
  if (result.status === 401) {
    await logout();
    return setError("Your session expired. Please log in again.", "Session expired", "warning");
  }
  if (!result.ok || !Array.isArray(result.data)) return setError(result.error || "Could not load chat history.", "Chat history");
  const incoming = result.data;
  const existing = reset ? [] : (chatMessages[userId] || []);
  const seen = new Set(existing.map((message) => message.id).filter(Boolean));
  const nextIncoming = incoming.filter((message) => !message.id || !seen.has(message.id));
  chatMessages[userId] = reset ? incoming : [...nextIncoming, ...existing];
  chatOffsets[userId] = offset + incoming.length;
  chatHasMore[userId] = incoming.length === 10;
  if (selectedChatUserId === userId) { renderChatWindow(); if (reset) scrollChatToBottom(); }
}

function renderChatWindow() {
  const chat = document.getElementById("chatWindow");
  if (!chat) return;
  if (!selectedChatUserId) return void (chat.innerHTML = `<div class="empty chat-empty-state">${messageIconSvg}<div>Select a conversation to start chatting.</div></div>`);
  const user = chatUsers.find((item) => item.user_id === selectedChatUserId);
  const messages = chatMessages[selectedChatUserId] || [];
  const isTyping = !!typingTimeouts[selectedChatUserId];
  const canChat = !!user?.online;
  const latestIncomingMessage = [...messages].reverse().find((message) => message.sender_id === selectedChatUserId && message.sender_nickname);
  const typingName = user?.nickname || latestIncomingMessage?.sender_nickname || "User";
  const typingLabel = `${typingName} is typing...`;
  const inputArea = canChat
    ? `<div class="chat-input"><textarea id="chatInput" rows="1" placeholder="Type a message..." onkeydown="handleChatInputKey(event)" oninput="handleChatInputTyping()"></textarea><button class="chat-send" onclick="sendMessage()">Send</button></div>`
    : `<div class="chat-input disabled"><textarea rows="1" disabled placeholder="This user is offline"></textarea><button class="chat-send" disabled>Send</button></div>`;
  chat.innerHTML = `<div class="chat-room"><div class="chat-header"><div><h3 class="chat-title">Chat with ${escapeHtml(user?.nickname || "User")}</h3><div class="chat-status">${canChat ? "Online now" : "Offline. Chat is available only while the user is online."}</div>${isTyping && canChat ? `<div class="chat-typing">${escapeHtml(typingLabel)}</div>` : ""}</div></div><div class="chat-messages" id="chatMessages">${messages.length ? messages.map(renderChatMessage).join("") : `<div class="empty">No messages yet.</div>`}</div>${inputArea}</div>`;
  attachHistoryScroll();
}

function renderChatMessage(message) {
  const isOutgoing = message.sender_id === currentUser?.id;
  return `<div class="chat-msg-row ${isOutgoing ? "outgoing" : "incoming"}"><div class="chat-msg"><div class="chat-msg-meta"><span class="chat-msg-name">${escapeHtml(message.sender_nickname || "Unknown")}</span><span class="chat-msg-time">${escapeHtml(formatMessageTime(message.created_at))}</span></div><div class="chat-msg-text">${escapeHtml(message.content || "")}</div></div></div>`;
}

function attachHistoryScroll() {
  const messagesDiv = document.getElementById("chatMessages");
  if (!messagesDiv || !selectedChatUserId) return;
  const userId = selectedChatUserId;
  const onScroll = throttle(async () => {
    if (Date.now() < suppressChatHistoryLoadUntil) return;
    if (messagesDiv.scrollTop > 30 || !chatHasMore[userId] || chatLoading[userId]) return;
    const previousHeight = messagesDiv.scrollHeight;
    await loadChatHistory(userId, false);
    const refreshed = document.getElementById("chatMessages");
    if (refreshed) refreshed.scrollTop = refreshed.scrollHeight - previousHeight;
  }, 250);
  messagesDiv.addEventListener("scroll", onScroll);
}

function scrollChatToBottom() {
  suppressChatHistoryLoadUntil = Date.now() + 400;
  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      const messagesDiv = document.getElementById("chatMessages");
      if (messagesDiv) messagesDiv.scrollTop = messagesDiv.scrollHeight;
    });
  });
}

function handleChatInputTyping() {
  const input = document.getElementById("chatInput");
  const user = chatUsers.find((item) => item.user_id === selectedChatUserId);
  if (!user?.online) return;
  if (!selectedChatUserId || !input || !input.value.trim() || !ws || ws.readyState !== WebSocket.OPEN) return;
  const now = Date.now();
  if (now < (typingThrottleByUser[selectedChatUserId] || 0)) return;
  typingThrottleByUser[selectedChatUserId] = now + 350;
  ws.send(JSON.stringify({ type: "typing", receiver_id: selectedChatUserId }));
}

function handleChatInputKey(event) { if (event.key === "Enter" && !event.shiftKey) { event.preventDefault(); sendMessage(); } }

function sendMessage() {
  const input = document.getElementById("chatInput");
  const message = input ? input.value.trim() : "";
  if (!message) return;
  const user = chatUsers.find((item) => item.user_id === selectedChatUserId);
  if (!user?.online) return showOfflineChatNotice(selectedChatUserId);
  if (!ws || ws.readyState !== WebSocket.OPEN) return setError("Chat connection is not ready yet. Please try again.", "Chat unavailable");
  const receiverId = selectedChatUserId;
  const clientMessageId = makeClientMessageId();
  const createdAt = new Date().toISOString();
  // Add the message immediately as pending for a faster user experience.
  // The backend later confirms it with a real database ID.
  mergeChatMessage(receiverId, { client_message_id: clientMessageId, sender_id: currentUser.id, sender_nickname: currentUser.nickname, receiver_id: receiverId, content: message, created_at: createdAt, pending: true });
  // Send the message data through WebSocket instead of HTTP so it arrives live.
  ws.send(JSON.stringify({ type: "message", client_message_id: clientMessageId, receiver_id: receiverId, content: message }));
  input.value = "";
  renderChatWindow();
  scrollChatToBottom();
  updateChatUserPreview(receiverId, message, createdAt);
  renderChatSidebar();
}

function throttle(fn, wait) {
  let lastRun = 0, timeoutId = null;
  return (...args) => {
    const now = Date.now(), remaining = wait - (now - lastRun);
    if (remaining <= 0) {
      if (timeoutId) clearTimeout(timeoutId);
      timeoutId = null;
      lastRun = now;
      fn(...args);
      return;
    }
    if (!timeoutId) timeoutId = setTimeout(() => { lastRun = Date.now(); timeoutId = null; fn(...args); }, remaining);
  };
}

function escapeHtml(text) {
  const div = document.createElement("div");
  div.textContent = text == null ? "" : String(text);
  return div.innerHTML;
}

function formatMessageTime(value) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return String(value);
  return date.toLocaleString([], { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" });
}

async function init() {
  clearError();
  if (window.__FORUM_ERROR__) {
    const error = window.__FORUM_ERROR__;
    return renderFatalPage(error.title || "Something went wrong", error.message || "Please try again.", "Back to Forum", "goHome()");
  }
  const result = await apiRequest("/profile", "GET");
  if (result.ok && result.data) {
    currentUser = result.data;
    return renderForum();
  }
  if (result.status !== 401) return renderFatalPage("Could not start the forum", result.error || "Please try again.", "Try again", "init()");
  currentUser = null;
  renderForum();
}

init();

window.addEventListener("resize", () => {
  if (!currentUser) return;
  const wasOpen = isMessagesPanelOpen;
  syncResponsiveState(false);
  if (wasOpen !== isMessagesPanelOpen) updateLayoutVisibility();
  togglePostComposer(!currentPost);
});
