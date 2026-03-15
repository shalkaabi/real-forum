const app = document.getElementById("app");
let currentUser = null;
let posts = [];
let categories = [];
let currentPost = null;
let selectedFeedCategory = "all";
let isCategoryPanelOpen = false;
let isMessagesPanelOpen = false;
let postsRefreshTimer = null;
let categoriesRefreshTimer = null;

// WebSocket connection for real-time chat
let ws = null;
let chatUsers = [];
let selectedChatUserId = null;
let chatMessages = {};
let chatOffsets = {};
let chatHasMore = {};
let chatLoading = {};
let chatUsersRefreshTimer = null;
let typingTimeouts = {};
let typingThrottleUntil = 0;
let unreadCounts = {};
let notifications = [];
let unreadCount = 0;
let notificationRefreshTimer = null;
let notificationsPanelOpen = false;
let avatarPreview = null;

// API helper functions
async function apiRequest(endpoint, method = "GET", body = null) {
  const options = {
    method,
    headers: {
      "Content-Type": "application/json",
    },
    credentials: "include", // Include cookies for session
  };

  if (body) {
    options.body = JSON.stringify(body);
  }

  try {
    const response = await fetch(endpoint, options);
    const text = await response.text();
    
    // Try to parse as JSON, fallback to text
    try {
      return { ok: response.ok, data: JSON.parse(text), status: response.status };
    } catch {
      return { ok: response.ok, data: text, status: response.status };
    }
  } catch (error) {
    console.error("API Error:", error);
    return { ok: false, data: error.message, status: 500 };
  }
}

// Reaction helpers
async function loadReactions(entityType, id) {
  const endpoint = entityType === 'post' ? `/posts/${id}/reactions` : `/comments/${id}/reactions`;
  const result = await apiRequest(endpoint);
  if (result.ok) {
    const data = result.data;
    return {
      likes: data.likes || data.Likes || 0,
      dislikes: data.dislikes || data.Dislikes || 0
    };
  }
  return { likes: 0, dislikes: 0 };
}

window.react = async (entityType, id, reaction) => {
  const entities = entityType === 'post' ? posts : (window.currentComments || []);
  const entity = entities.find(e => e.id === id) || (entityType === 'post' && currentPost && currentPost.id === id ? currentPost : null);

  if (!entity || !entity.reactions) return;

  const success = await reactTo(entityType, id, reaction);
  if (success) {
    const wasActive = entity.myReaction === reaction;
    const wasLike = entity.myReaction === 'like';
    const wasDislike = entity.myReaction === 'dislike';

    if (wasActive) {
      // Remove
      entity.reactions.likes -= 1;
      entity.reactions.dislikes -= 1;
      entity.myReaction = null;
    } else {
      // Add new or switch
      if (wasLike) entity.reactions.likes -= 1;
      if (wasDislike) entity.reactions.dislikes -= 1;
      entity.myReaction = reaction;
      if (reaction === 'like') entity.reactions.likes += 1;
      if (reaction === 'dislike') entity.reactions.dislikes += 1;
    }

    // Re-render
    if (entityType === 'post' && !currentPost) {
      renderFeed();
    } else if (currentPost) {
      viewPost(currentPost.id);
    }

    // Refetch
    setTimeout(async () => {
      entity.reactions = await loadReactions(entityType, id);
    }, 500);
  }
};

async function reactTo(entityType, id, reaction) {
  const endpoint = entityType === 'post' ? `/reactions` : `/comments/${id}/react`;
  const body = entityType === 'post' ? { post_id: id, reaction } : { reaction };
  const result = await apiRequest(endpoint, 'POST', body);
  if (result.ok) {
    return true;
  }
  alert(`Failed to ${reaction} ${entityType}`);
  return false;
}

function renderReactions(entityType, data, myReaction = null, onReact) {
  const activeClass = (r) => myReaction === r ? 'active' : '';
  return `
    <div class="reactions">
      <button class="btn btn-ghost btn-reaction ${activeClass('like')}" onclick="react('${entityType}', '${data.id}', 'like')" title="Like">
        👍 ${data.likes}
      </button>
      <button class="btn btn-ghost btn-reaction ${activeClass('dislike')}" onclick="react('${entityType}', '${data.id}', 'dislike')" title="Dislike">
        👎 ${data.dislikes}
      </button>
    </div>
  `;
}

// Render functions
async function loadNotifications() {
  if (!currentUser) return;
  const result = await apiRequest("/notifications");
  if (result.ok && Array.isArray(result.data)) {
    notifications = result.data;
    unreadCount = notifications.filter(n => !n.read).length;
    updateNotificationBadge();
  }
}

function updateNotificationBadge() {
  const badge = document.querySelector(".notification-badge");
  if (badge) {
    badge.textContent = unreadCount > 99 ? "99+" : unreadCount;
    badge.style.display = unreadCount > 0 ? "flex" : "none";
  }
}

async function markNotificationRead(id) {
  await apiRequest(`/notifications/read?id=${encodeURIComponent(id)}`);
  await loadNotifications();
}

function toggleNotificationsPanel() {
  notificationsPanelOpen = !notificationsPanelOpen;
  const panel = document.getElementById("notificationsPanel");
  const btn = document.getElementById("notificationBtn");
  if (panel && btn) {
    panel.style.display = notificationsPanelOpen ? "block" : "none";
    btn.classList.toggle("active", notificationsPanelOpen);
  }
}

function renderNotificationsPanel() {
  if (notifications.length === 0) {
    return `<div class="empty">No notifications</div>`;
  }
  
  return notifications.slice(0, 10).map(n => {
    let actionText = 'interacted with';
    if (n.type === 'comment') actionText = 'commented on';
    else if (n.type === 'like') actionText = 'liked';
    else if (n.type === 'dislike') actionText = 'disliked';
    
    let targetText = 'post';
    if (n.comment_id) targetText = 'comment';
    else if (n.post_id) targetText = 'post';
    
    return `
      <div class="notification-item ${n.read ? 'read' : 'unread'}">
        <div class="notification-text">
          <strong>${escapeHtml(n.actor)}</strong> ${actionText} your ${targetText}
          ${n.post_id ? `<button class="btn btn-ghost btn-xs" onclick="viewPost('${n.post_id}')">View</button>` : ''}
        </div>
        <div class="notification-time">${formatMessageTime(n.created_at)}</div>
        ${!n.read ? `<button class="mark-read-btn" onclick="markNotificationRead('${n.id}')">Mark read</button>` : ''}
      </div>
    `;
  }).join("") + (notifications.length > 10 ? '<div class="more">More...</div>' : '');
}


function renderLogin() {
  app.innerHTML = `
    <div class="auth-page">
      <div class="auth-card">
        <div class="brand">
          <div>
            <div class="brand-title forum-word">Forum</div>
            <div class="brand-sub">Connect, discuss, and share ideas.</div>
          </div>
        </div>
        <h2 class="auth-title">Sign in</h2>
        <div class="field">
          <label>Nickname or Email</label>
          <input id="loginUser" class="input" placeholder="name@example.com">
        </div>
        <div class="field">
          <label>Password</label>
          <input id="loginPass" class="input" type="password" placeholder="Your password">
        </div>
        <button class="btn btn-primary btn-block" onclick="login()">Login</button>
        <p>Don't have an account? <a href="#" onclick="renderRegister()">Register</a></p>
      </div>
    </div>
  `;
}

function renderRegister() {
  app.innerHTML = `
    <div class="auth-page">
      <div class="auth-card">
        <div class="brand">
          <div>
            <div class="brand-title forum-word">Forum</div>
            <div class="brand-sub">Create your professional profile.</div>
          </div>
        </div>
        <h2 class="auth-title">Create account</h2>
        <div class="field">
          <label>Nickname *</label>
          <input id="nick" class="input" placeholder="Your public name (min 3 chars)">
        </div>
        <div class="field">
          <label>Age</label>
          <input id="age" class="input" type="number" placeholder="18">
        </div>
        <div class="field">
          <label>Gender</label>
          <select id="gender" class="input">
            <option value="">Select...</option>
            <option value="Male">Male</option>
            <option value="Female">Female</option>
          </select>
        </div>
        <div class="field">
          <label>First name</label>
          <input id="fname" class="input" placeholder="First name">
        </div>
        <div class="field">
          <label>Last name</label>
          <input id="lname" class="input" placeholder="Last name">
        </div>
        <div class="field">
          <label>Email *</label>
          <input id="email" class="input" placeholder="name@example.com">
        </div>
        <div class="field">
          <label>Password *</label>
          <input id="pass" class="input" type="password" placeholder="Min 8 chars, uppercase, lowercase, number, special char">
        </div>
        <button class="btn btn-primary btn-block" onclick="register()">Register</button>
        <p>Already have an account? <a href="#" onclick="renderRegister()">Sign in</a></p>
      </div>
    </div>
  `;
}

async function renderForum() {
  // Fetch categories first
  await loadCategories();
  const layoutClasses = ["layout"];
  if (!isCategoryPanelOpen) layoutClasses.push("categories-collapsed");
  if (!isMessagesPanelOpen) layoutClasses.push("messages-collapsed");
  
  app.innerHTML = `
    <header class="topbar">
      <nav class="nav">
        <div class="brand-inline">
          <span class="forum-word">Forum</span>
        </div>
        <div class="nav-actions">
          <div class="user-chip" id="userChip">
            ${currentUser.avatar ? `<img src="/uploads/avatars/${currentUser.avatar}" alt="Avatar" class="user-avatar">` : ''}
            <span>${currentUser.nickname}</span>
          </div>
          <button id="notificationBtn" class="notification-btn" onclick="toggleNotificationsPanel()" title="Notifications">
            <svg class="bull-icon" viewBox="0 0 24 24" height="20" width="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
              <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
            </svg>
            <span class="notification-badge">0</span>
          </button>
          <button class="btn btn-ghost" onclick="renderProfile()">Profile</button>
          <button class="btn btn-ghost" onclick="logout()">Logout</button>
        </div>
      </nav>
    </header>
    <main id="forumLayout" class="${layoutClasses.join(" ")}">
      <aside id="categoryPanel" class="panel category-panel-wrap ${isCategoryPanelOpen ? "" : "collapsed"}">
        <div class="panel-header">
          <div>
            <h2>Categories</h2>
            <div class="muted">Filter community posts</div>
          </div>
          <button class="btn btn-ghost category-toggle-btn" onclick="toggleCategoryPanel()">
            <span class="filter-icon">
              <span></span><span></span><span></span>
            </span>
          </button>
        </div>
        <div id="categoryFilters" class="category-filters"></div>
      </aside>
      <section class="panel forum-panel">
        <div class="forum-content">
          <div class="panel-header">
            <h2>Start a Post</h2>
            <p>Share updates, questions, or ideas with the community.</p>
          </div>
          <div class="composer">
            <select id="postCategory" class="input">
              <option value="">Select Category</option>
              ${categories.map(c => `<option value="${c.name}">${c.name}</option>`).join("")}
            </select>
            <input id="postTitle" class="input" placeholder="Post Title">
            <textarea id="postContent" class="input textarea" placeholder="Write something thoughtful..."></textarea>
            <div class="composer-actions">
              <button class="btn btn-primary" onclick="createPost()">Publish</button>
            </div>
          </div>
          <div class="panel-header">
            <h2>Community Feed</h2>
            <div class="muted">Latest discussions from your network.</div>
          </div>
          <div id="feed" class="feed"></div>
        </div>
      </section>
      <aside id="messagesPanel" class="panel chat-panel ${isMessagesPanelOpen ? "" : "collapsed"}">
        <div class="panel-header">
          <div>
            <h2>Messages</h2>
            <div class="muted">Private conversations</div>
          </div>
          <button class="btn btn-ghost messages-toggle-btn" onclick="toggleMessagesPanel()">
            <span class="messages-icon"></span>
          </button>
        </div>
        <div class="chat-shell">
          <div class="chat-sidebar" id="chatSidebar"></div>
          <div class="chat-window" id="chatWindow"></div>
        </div>
      </aside>
    </main>
    <div id="notificationsPanel" class="notifications-panel" style="display:none; position:fixed; top:80px; right:20px; z-index:1000;">
      <div class="panel-header">
        <h3>Notifications</h3>
        <button class="btn btn-ghost btn-xs" onclick="markAllRead()">Mark all</button>
      </div>
      <div id="notificationsList" class="notifications-list"></div>
    </div>
  `;

  renderCategoryFilters();
  
  await loadPosts();
  renderFeed();
  connectWebSocket();
  await loadChatUsers();
  loadNotifications(); // Initial load
  stopLiveSync();
  if (chatUsersRefreshTimer) clearInterval(chatUsersRefreshTimer);
  chatUsersRefreshTimer = setInterval(loadChatUsers, 5000);
  postsRefreshTimer = setInterval(refreshPostsLive, 4000);
  categoriesRefreshTimer = setInterval(refreshCategoriesLive, 12000);
  notificationRefreshTimer = setInterval(loadNotifications, 5000);
}

async function renderProfile() {
  if (!currentUser) {
    renderForum();
    return;
  }

  const avatarUrl = currentUser.avatar ? `/uploads/avatars/${currentUser.avatar}` : '/uploads/avatars/default.png';
  
  app.innerHTML = `
    <div class="profile-page">
      <div class="profile-card">
        <div class="profile-header">
          <h1>My Profile</h1>
          <button class="btn btn-ghost" onclick="renderForum()">← Back to Forum</button>
        </div>
        <div class="profile-avatar-section">
          <div class="avatar-container">
            <img id="avatarPreview" src="${avatarUrl}" alt="Profile Avatar" class="avatar-preview">
            <label for="avatarInput" class="avatar-upload-btn">Change Avatar</label>
            <input id="avatarInput" type="file" accept="image/jpeg,image/png" class="avatar-input">
          </div>
        </div>
        <form id="profileForm" class="profile-form">
          <div class="field">
            <label>Nickname</label>
            <input id="profileNickname" class="input" value="${escapeHtml(currentUser.nickname || '')}">
          </div>
          <div class="field">
            <label>First Name</label>
            <input id="profileFirstName" class="input" value="${escapeHtml(currentUser.first_name || '')}">
          </div>
          <div class="field">
            <label>Last Name</label>
            <input id="profileLastName" class="input" value="${escapeHtml(currentUser.last_name || '')}">
          </div>
          <div class="field">
            <label>Age</label>
            <input id="profileAge" class="input" type="number" value="${currentUser.age || ''}">
          </div>
          <div class="field">
            <label>Gender</label>
            <select id="profileGender" class="input">
              <option value="">Select...</option>
              <option value="Male" ${currentUser.gender === 'Male' ? 'selected' : ''}>Male</option>
              <option value="Female" ${currentUser.gender === 'Female' ? 'selected' : ''}>Female</option>
            </select>
          </div>
          <button type="submit" class="btn btn-primary btn-block">Save Changes</button>
        </form>
      </div>
    </div>
  `;

  // Event listeners
  document.getElementById('avatarInput').addEventListener('change', handleAvatarChange);
  document.getElementById('profileForm').addEventListener('submit', handleProfileSave);
}

function handleAvatarChange(e) {
  const file = e.target.files[0];
  if (!file) return;

  const reader = new FileReader();
  reader.onload = (e) => {
    avatarPreview = e.target.result;
    document.getElementById('avatarPreview').src = avatarPreview;
  };
  reader.readAsDataURL(file);
}

async function handleProfileSave(e) {
  e.preventDefault();

  const updateData = {
    nickname: document.getElementById('profileNickname').value,
    first_name: document.getElementById('profileFirstName').value,
    last_name: document.getElementById('profileLastName').value,
    age: parseInt(document.getElementById('profileAge').value) || 0,
    gender: document.getElementById('profileGender').value,
  };

  const result = await apiRequest('/profile', 'PUT', updateData);
  if (result.ok) {
    currentUser = { ...currentUser, ...updateData };
    if (avatarPreview) {
      await uploadAvatar();
    }
    renderForum();
    alert('Profile updated!');
  } else {
    alert('Failed to update profile: ' + (result.data.error || result.data));
  }
}

async function uploadAvatar() {
  const avatarInput = document.getElementById('avatarInput');
  const file = avatarInput.files[0];
  if (!file) return;

  const formData = new FormData();
  formData.append('avatar', file);

  const options = {
    method: 'POST',
    body: formData,
    credentials: 'include',
  };

  const result = await fetch('/profile/avatar', options);
  if (result.ok) {
    const data = await result.json();
    currentUser.avatar = data.avatar_url.split('/').pop();
  }
}

// Auth functions
async function register() {
  const user = {
    nickname: document.getElementById("nick").value,
    email: document.getElementById("email").value,
    password: document.getElementById("pass").value,
    first_name: document.getElementById("fname").value,
    last_name: document.getElementById("lname").value,
    age: parseInt(document.getElementById("age").value) || 0,
    gender: document.getElementById("gender").value,
  };

  // Basic validation
  if (!user.nickname || !user.email || !user.password) {
    alert("Please fill in required fields (nickname, email, password)");
    return;
  }

  const result = await apiRequest("/register", "POST", user);
  
  if (result.ok) {
    alert("Registration successful! Please login.");
    renderLogin();
  } else {
    alert("Registration failed: " + (result.data.error || result.data));
  }
}

async function login() {
  const userInput = document.getElementById("loginUser").value;
  const pass = document.getElementById("loginPass").value;

  if (!userInput || !pass) {
    alert("Please enter username/email and password");
    return;
  }

  const result = await apiRequest("/login", "POST", {
    identifier: userInput,
    password: pass,
  });

  if (result.ok) {
    // Fetch user profile to get nickname
    const profileResult = await apiRequest("/profile", "GET");
    if (profileResult.ok && profileResult.data) {
      currentUser = profileResult.data;
    } else {
      // Fallback to using the login input as nickname
      currentUser = { nickname: userInput };
    }
    renderForum();
  } else {
    alert("Login failed: " + (result.data.error || result.data));
  }
}

async function logout() {
  if (notificationRefreshTimer) {
    clearInterval(notificationRefreshTimer);
    notificationRefreshTimer = null;
  }
  // Close WebSocket
  if (ws) {
    ws.close();
    ws = null;
  }
  if (chatUsersRefreshTimer) {
    clearInterval(chatUsersRefreshTimer);
    chatUsersRefreshTimer = null;
  }
  stopLiveSync();
  
  // Clear session
  await apiRequest("/logout", "POST");
  currentUser = null;
  notifications = [];
  unreadCount = 0;
  chatUsers = [];
  selectedChatUserId = null;
  chatMessages = {};
  chatOffsets = {};
  chatHasMore = {};
  chatLoading = {};
  Object.values(typingTimeouts).forEach((timer) => clearTimeout(timer));
  typingTimeouts = {};
  typingThrottleUntil = 0;
  renderLogin();
}

function stopLiveSync() {
  if (postsRefreshTimer) {
    clearInterval(postsRefreshTimer);
    postsRefreshTimer = null;
  }
  if (categoriesRefreshTimer) {
    clearInterval(categoriesRefreshTimer);
    categoriesRefreshTimer = null;
  }
}

async function refreshPostsLive() {
  if (!currentUser) return;
  const before = JSON.stringify(posts || []);
  await loadPosts();
  const after = JSON.stringify(posts || []);
  if (before !== after && !currentPost) {
    renderFeed();
  }
}

async function refreshCategoriesLive() {
  if (!currentUser) return;
  const before = JSON.stringify(categories || []);
  await loadCategories();
  const after = JSON.stringify(categories || []);
  if (before !== after) {
    renderCategoryFilters();
  }
}

// Categories
async function loadCategories() {
  const result = await apiRequest("/categories", "GET");
  if (result.ok && result.data) {
    categories = Array.isArray(result.data) ? [...result.data] : [];

    const generalIndex = categories.findIndex(
      (c) => c && typeof c.name === "string" && c.name.trim().toLowerCase() === "general"
    );

    if (generalIndex > 0) {
      const [generalCategory] = categories.splice(generalIndex, 1);
      categories.unshift(generalCategory);
    }
  }
}

// Posts
async function loadPosts() {
  const result = await apiRequest("/posts", "GET");
  if (result.ok && result.data) {
    const postList = result.data;
    posts = postList.map(p => ({
      ...p,
      reactions: {
        likes: p.likes || 0,
        dislikes: p.dislikes || 0
      },
      myReaction: null
    }));
  }
}

async function createPost() {
  const title = document.getElementById("postTitle").value.trim();
  const content = document.getElementById("postContent").value.trim();
  const category = document.getElementById("postCategory").value;

  if (!title || !content) {
    alert("Please enter a title and content");
    return;
  }

  const postData = {
    title: title,
    content: content,
    categories: category ? [category] : [],
  };

  const result = await apiRequest("/posts", "POST", postData);

  if (result.ok) {
    // Clear form
    document.getElementById("postTitle").value = "";
    document.getElementById("postContent").value = "";
    document.getElementById("postCategory").value = "";
    
    // Reload posts
    await loadPosts();
    renderFeed();
  } else {
    alert("Failed to create post: " + (result.data.error || result.data));
  }
}

async function deletePost(postId) {
  if (!confirm("Are you sure you want to delete this post?")) {
    return;
  }

  let result = await apiRequest(`/posts/${encodeURIComponent(postId)}`, "DELETE");
  if (!result.ok) {
    // Fallback for handlers that expect query parameter style.
    result = await apiRequest(`/posts?post_id=${encodeURIComponent(postId)}`, "DELETE");
  }
  
  if (result.ok) {
    await loadPosts();
    renderFeed();
  } else {
    alert("Failed to delete post: " + (result.data.error || result.data));
  }
}

function renderFeed() {
  const feed = document.getElementById("feed");
  if (!feed) return;

  const notificationsList = document.getElementById("notificationsList");
  if (notificationsList) {
    notificationsList.innerHTML = renderNotificationsPanel();
  }

  const filteredPosts = getFilteredPosts();

  if (!filteredPosts || filteredPosts.length === 0) {
    const categoryLabel = selectedFeedCategory === "all" ? "all categories" : selectedFeedCategory;
    feed.innerHTML = `
      <div class="empty">No posts found for ${escapeHtml(categoryLabel)}.</div>
    `;
    return;
  }
  
  feed.innerHTML = filteredPosts.map((p) => `
    <div class="card post-card">
      <div class="post-head">
        <span class="chip">${p.categories ? p.categories.join(", ") : "General"}</span>
        <span class="meta">by ${p.author || "Unknown"}</span>
      </div>
      <h3>${escapeHtml(p.title)}</h3>
      <p>${escapeHtml(p.content)}</p>
      <div class="post-actions">
        ${renderReactions('post', p, p.myReaction)}
        <button class="btn btn-ghost" onclick="viewPost('${p.id}')">View Comments</button>
        ${p.user_id === currentUser?.id ? `<button class="btn btn-ghost" onclick="deletePost('${p.id}')">Delete</button>` : ""}
      </div>
    </div>
  `).join("");
}

function getFilteredPosts() {
  if (!Array.isArray(posts)) return [];
  if (selectedFeedCategory === "all") return posts;

  const selected = selectedFeedCategory.toLowerCase();
  return posts.filter((post) => {
    if (!Array.isArray(post.categories) || post.categories.length === 0) {
      return selected === "general";
    }
    return post.categories.some((cat) => (cat || "").toLowerCase() === selected);
  });
}

function renderCategoryFilters() {
  const container = document.getElementById("categoryFilters");
  if (!container) return;

  const options = [
    { key: "all", label: "All Categories" },
    ...categories.map((c) => ({ key: c.name, label: c.name })),
  ];

  container.innerHTML = options
    .map((opt) => {
      const active = selectedFeedCategory.toLowerCase() === opt.key.toLowerCase();
      return `
        <button class="category-filter-btn ${active ? "active" : ""}" onclick='setFeedCategory(${JSON.stringify(opt.key)})'>
          ${escapeHtml(opt.label)}
        </button>
      `;
    })
    .join("");
}

function setFeedCategory(categoryName) {
  selectedFeedCategory = (categoryName || "all").toLowerCase();
  renderCategoryFilters();
  renderFeed();
}

function updateLayoutVisibility() {
  const panel = document.getElementById("categoryPanel");
  const messagesPanel = document.getElementById("messagesPanel");
  const layout = document.getElementById("forumLayout");
  const categoryToggleBtn = document.querySelector(".category-toggle-btn");
  const messagesToggleBtn = document.querySelector(".messages-toggle-btn");
  if (!panel || !messagesPanel || !layout || !categoryToggleBtn || !messagesToggleBtn) return;

  panel.classList.toggle("collapsed", !isCategoryPanelOpen);
  messagesPanel.classList.toggle("collapsed", !isMessagesPanelOpen);
  layout.classList.toggle("categories-collapsed", !isCategoryPanelOpen);
  layout.classList.toggle("messages-collapsed", !isMessagesPanelOpen);

  categoryToggleBtn.setAttribute("aria-label", isCategoryPanelOpen ? "Close categories" : "Open categories");
  categoryToggleBtn.setAttribute("aria-expanded", isCategoryPanelOpen ? "true" : "false");
  messagesToggleBtn.setAttribute("aria-label", isMessagesPanelOpen ? "Close messages" : "Open messages");
  messagesToggleBtn.setAttribute("aria-expanded", isMessagesPanelOpen ? "true" : "false");
}

function toggleCategoryPanel() {
  isCategoryPanelOpen = !isCategoryPanelOpen;
  updateLayoutVisibility();
}

function toggleMessagesPanel() {
  isMessagesPanelOpen = !isMessagesPanelOpen;
  updateLayoutVisibility();
}

async function viewPost(postId) {
  currentPost = posts.find(p => p.id === postId);
  if (!currentPost) return;

  // Fetch reactions for currentPost if not loaded
  if (!currentPost.reactions) {
    currentPost.reactions = await loadReactions('post', postId);
    currentPost.myReaction = null;
  }

  // Fetch comments for this post
  const result = await apiRequest(`/comments?post_id=${postId}`, "GET"); // Note: backend uses query param
  let comments = [];
  if (result.ok && result.data) {
    window.currentComments = await Promise.all(result.data.map(async (c) => {
      c.reactions = await loadReactions('comment', c.id);
      c.myReaction = null;
      return c;
    }));
    comments = window.currentComments;
  }

  const feed = document.getElementById("feed");

  // Clear feed and show ONLY the selected post + comments (no other posts list)
  feed.innerHTML = `
    <div class="post-detail-view">
      <div class="card post-card full-post">
        <div class="post-head">
          <span class="chip">${currentPost.categories ? currentPost.categories.join(", ") : "General"}</span>
          <span class="meta">by ${currentPost.author || "Unknown"}</span>
        </div>
        <h3>${escapeHtml(currentPost.title)}</h3>
        <p>${escapeHtml(currentPost.content)}</p>
        <div class="post-actions">
          ${renderReactions('post', currentPost, currentPost.myReaction)}
          <button class="btn btn-ghost" onclick="backToFeed()">← Back to Feed</button>
        </div>
      </div>
      
      <div class="card comments-section">
        <h3>Comments</h3>
        ${comments && comments.length > 0 
          ? comments.map(c => `
            <div class="message">
              <strong>${escapeHtml(c.author || "Unknown")}:</strong> ${escapeHtml(c.content)}
              <div class="post-actions">
                ${renderReactions('comment', c, c.myReaction)}
              </div>
            </div>
          `).join("")
          : `<div class="empty">No comments yet.</div>`
        }
        
        <div class="field">
          <label>Add a comment</label>
          <input id="commentInput" class="input" placeholder="Write a comment...">
        </div>
        <div class="post-actions">
          <button class="btn btn-primary" onclick="addComment('${postId}')">Comment</button>
        </div>
      </div>
    </div>
  `;
}

// Separate function to explicitly go back to full feed (clear currentPost state)
function backToFeed() {
  currentPost = null;
  window.currentComments = [];
  renderForum();
}

async function addComment(postId) {
  const content = document.getElementById("commentInput").value.trim();
  
  if (!content) {
    alert("Please enter a comment");
    return;
  }

  const result = await apiRequest("/comments/", "POST", {
    post_id: postId,
    content: content,
  });

  if (result.ok) {
    // Reload the post view to show new comment
    viewPost(postId);
  } else {
    alert("Failed to add comment: " + (result.data.error || result.data));
  }
}

// WebSocket for real-time chat
function connectWebSocket() {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const wsUrl = `${protocol}//${window.location.host}/ws`;

  ws = new WebSocket(wsUrl);

  ws.onopen = () => {
    console.log("WebSocket connected");
  };

  ws.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data);
      handleWebSocketMessage(data);
    } catch (e) {
      console.log("Received:", event.data);
    }
  };

  ws.onclose = () => {
    console.log("WebSocket disconnected");
    if (currentUser) {
      setTimeout(connectWebSocket, 5000);
    }
  };

  ws.onerror = (error) => {
    console.error("WebSocket error:", error);
  };
}

function handleWebSocketMessage(data) {
  if (data.type === "reaction_update") {
    const { entity_type, entity_id, likes, dislikes } = data;
    if (entity_type === 'post') {
      let post = posts.find(p => p.id === entity_id) || (currentPost && currentPost.id === entity_id ? currentPost : null);
      if (post && post.reactions) {
        post.reactions.likes = likes;
        post.reactions.dislikes = dislikes;
        if (currentPost && currentPost.id === entity_id) {
          viewPost(entity_id);
        } else {
          renderFeed();
        }
      }
    }
  }
  if (data.type === "notification") {
    loadNotifications();
    return;
  }
  if (data.type === "typing") {
    handleTypingEvent(data.sender_id);
    return;
  }
  if (data.type !== "message") return;

  const senderId = data.sender_id;
  if (!senderId) return;

  if (!chatMessages[senderId]) chatMessages[senderId] = [];
  chatMessages[senderId].push({
    sender_id: senderId,
    sender_nickname: data.sender_nickname || "Unknown",
    content: data.content || "",
    created_at: data.created_at || new Date().toISOString(),
  });

  // Track unread count if not current chat
  if (senderId !== selectedChatUserId) {
    unreadCounts[senderId] = (unreadCounts[senderId] || 0) + 1;
  }

  loadChatUsers();

  if (selectedChatUserId === senderId) {
    renderChatWindow();
    scrollChatToBottom();
  }
}

function handleTypingEvent(senderId) {
  if (!senderId) return;

  if (typingTimeouts[senderId]) {
    clearTimeout(typingTimeouts[senderId]);
  }

  typingTimeouts[senderId] = setTimeout(() => {
    delete typingTimeouts[senderId];
    if (selectedChatUserId === senderId) {
      renderChatWindow();
    }
  }, 1600);

  if (selectedChatUserId === senderId) {
    renderChatWindow();
  }
}

async function loadChatUsers() {
  const result = await apiRequest("/chat/users", "GET");
  if (result.ok && Array.isArray(result.data)) {
    chatUsers = result.data;
    renderChatSidebar();
    if (selectedChatUserId && !chatUsers.some((u) => u.user_id === selectedChatUserId)) {
      selectedChatUserId = null;
      renderChatWindow();
    }
  }
}

function renderChatSidebar() {
  const sidebar = document.getElementById("chatSidebar");
  if (!sidebar) return;

  if (!chatUsers || chatUsers.length === 0) {
    sidebar.innerHTML = `<div class="empty">No users found.</div>`;
    return;
  }

  sidebar.innerHTML = chatUsers
    .map((u) => {
      const preview = u.last_message ? escapeHtml(u.last_message) : "No messages yet";
      const statusClass = u.online ? "online" : "offline";
      const activeClass = selectedChatUserId === u.user_id ? "active" : "";
      const unreadCount = unreadCounts[u.user_id] || 0;
      const unreadBadge = unreadCount > 0 ? 
        `<div class="unread-badge">${unreadCount > 99 ? '99+' : unreadCount}</div>` : '';
      return `
        <button class="chat-user ${activeClass}" onclick="openChat('${u.user_id}')">
          <div class="chat-user-top">
            <span class="chat-user-name">${escapeHtml(u.nickname)}</span>
            <span class="chat-user-status ${statusClass}">${u.online ? "Online" : "Offline"}</span>
            ${unreadBadge}
          </div>
          <div class="chat-user-preview">${preview}</div>
        </button>
      `;
    })
    .join("");
}

async function openChat(userId) {
  selectedChatUserId = userId;
  unreadCounts[userId] = 0;
  chatMessages[userId] = [];
  chatOffsets[userId] = 0;
  chatHasMore[userId] = true;
  renderChatSidebar();
  renderChatWindow();
  await loadChatHistory(userId, true);
}

async function loadChatHistory(userId, reset = false) {
  if (!userId) return;
  if (chatLoading[userId]) return;
  if (!reset && chatHasMore[userId] === false) return;

  chatLoading[userId] = true;
  const offset = reset ? 0 : (chatOffsets[userId] || 0);
  const result = await apiRequest(`/messages?user_id=${encodeURIComponent(userId)}&limit=10&offset=${offset}`, "GET");
  chatLoading[userId] = false;

  if (!result.ok || !Array.isArray(result.data)) return;

  const incoming = result.data;
  if (reset) {
    chatMessages[userId] = incoming;
  } else {
    chatMessages[userId] = [...incoming, ...(chatMessages[userId] || [])];
  }

  chatOffsets[userId] = offset + incoming.length;
  chatHasMore[userId] = incoming.length === 10;

  if (selectedChatUserId === userId) {
    renderChatWindow();
    if (reset) {
      scrollChatToBottom();
    }
  }
}

function renderChatWindow() {
  const chat = document.getElementById("chatWindow");
  if (!chat) return;

  if (!selectedChatUserId) {
    chat.innerHTML = `<div class="empty">Select a user to start chatting.</div>`;
    return;
  }

  const user = chatUsers.find((u) => u.user_id === selectedChatUserId);
  const messages = chatMessages[selectedChatUserId] || [];
  const title = user ? user.nickname : "User";
  const isTyping = !!typingTimeouts[selectedChatUserId];

  chat.innerHTML = `
    <div class="chat-room">
      <div class="chat-header">
        <div>
          <h3 class="chat-title">Chat with ${escapeHtml(title)}</h3>
          <div class="chat-status">${user && user.online ? "Online now" : "Offline"}</div>
          ${isTyping ? `<div class="chat-typing">Typing...</div>` : ""}
        </div>
      </div>
      <div class="chat-messages" id="chatMessages">
        ${messages.length
          ? messages.map((m) => renderChatMessage(m)).join("")
          : `<div class="empty">No messages yet.</div>`
        }
      </div>
      <div class="chat-input">
        <textarea id="chatInput" rows="1" placeholder="Type a message..." onkeydown="handleChatInputKey(event)" oninput="handleChatInputTyping()"></textarea>
        <button class="chat-send" onclick="sendMessage()">Send</button>
      </div>
    </div>
  `;

  attachHistoryScroll();
}

function renderChatMessage(message) {
  const isOutgoing = message.sender_id === currentUser?.id;
  const rowClass = isOutgoing ? "outgoing" : "incoming";
  const sender = message.sender_nickname || "Unknown";
  const createdAt = formatMessageTime(message.created_at);

  return `
    <div class="chat-msg-row ${rowClass}">
      <div class="chat-msg">
        <div class="chat-msg-meta">
          <span class="chat-msg-name">${escapeHtml(sender)}</span>
          <span class="chat-msg-time">${escapeHtml(createdAt)}</span>
        </div>
        <div class="chat-msg-text">${escapeHtml(message.content || "")}</div>
      </div>
    </div>
  `;
}

function attachHistoryScroll() {
  const messagesDiv = document.getElementById("chatMessages");
  if (!messagesDiv || !selectedChatUserId) return;

  const userId = selectedChatUserId;
  const onScroll = throttle(async () => {
    if (messagesDiv.scrollTop > 30) return;
    if (!chatHasMore[userId] || chatLoading[userId]) return;

    const prevHeight = messagesDiv.scrollHeight;
    await loadChatHistory(userId, false);
    const refreshed = document.getElementById("chatMessages");
    if (refreshed) {
      refreshed.scrollTop = refreshed.scrollHeight - prevHeight;
    }
  }, 250);

  messagesDiv.addEventListener("scroll", onScroll);
}

function scrollChatToBottom() {
  const messagesDiv = document.getElementById("chatMessages");
  if (messagesDiv) {
    messagesDiv.scrollTop = messagesDiv.scrollHeight;
  }
}

function sendMessage() {
  if (!selectedChatUserId) return;

  const input = document.getElementById("chatInput");
  if (!input) return;

  const msg = input.value.trim();
  if (!msg) return;

  if (!ws || ws.readyState !== WebSocket.OPEN) {
    alert("Chat connection is not ready yet. Please try again.");
    return;
  }

  if (!chatMessages[selectedChatUserId]) chatMessages[selectedChatUserId] = [];
  chatMessages[selectedChatUserId].push({
    sender_id: currentUser.id,
    sender_nickname: currentUser.nickname,
    content: msg,
    created_at: new Date().toISOString(),
  });
  renderChatWindow();
  scrollChatToBottom();

  ws.send(JSON.stringify({
    type: "message",
    receiver_id: selectedChatUserId,
    content: msg,
  }));

  input.value = "";
  loadChatUsers();
}

function handleChatInputTyping() {
  if (!selectedChatUserId || !ws || ws.readyState !== WebSocket.OPEN) return;
  const now = Date.now();
  if (now < typingThrottleUntil) return;
  typingThrottleUntil = now + 900;

  ws.send(JSON.stringify({
    type: "typing",
    receiver_id: selectedChatUserId,
  }));
}

function handleChatInputKey(event) {
  if (event.key !== "Enter") return;
  if (event.shiftKey) return;

  event.preventDefault();
  sendMessage();
}

// Utility functions
function escapeHtml(text) {
  if (!text) return "";
  const div = document.createElement("div");
  div.textContent = text;
  return div.innerHTML;
}

function formatMessageTime(value) {
  if (!value) return "";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString([], {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function throttle(fn, wait) {
  let lastRun = 0;
  let timeoutId = null;

  return (...args) => {
    const now = Date.now();
    const remaining = wait - (now - lastRun);

    if (remaining <= 0) {
      if (timeoutId) clearTimeout(timeoutId);
      timeoutId = null;
      lastRun = now;
      fn(...args);
      return;
    }

    if (!timeoutId) {
      timeoutId = setTimeout(() => {
        lastRun = Date.now();
        timeoutId = null;
        fn(...args);
      }, remaining);
    }
  };
}

// Initialize - check if user is already logged in
async function init() {
  // Try to fetch profile to check if logged in
  const result = await apiRequest("/profile", "GET");
  
  if (result.ok && result.data) {
    currentUser = result.data;
    renderForum();
  } else {
    renderLogin();
  }
}

// Start the app
init();
