<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD


function getTimeAgo(date) {
    const seconds = Math.floor((Date.now() - new Date(date))/1000);

    const timePeriods = {
        year: 365 * 24 * 60 * 60,       // 31536000
        month: 30 * 24 * 60 * 60,       // 2592000
        week: 7 * 24 * 60 * 60,         // 604800
        day: 24 * 60 * 60,              // 86400
        hour: 60 * 60,                  // 3600
        minute: 60,                     // 60
        second: 1                       // 1
      };

    for (const [timePeriod, unitSeconds] of Object.entries(timePeriods)) {
        const periodValue = Math.floor(seconds/unitSeconds);
        if (periodValue >= 1) {
            return `${periodValue} ${timePeriod}${periodValue === 1 ? '': 's'} ago.`;
        }
    }
    return 'Just now.';
}



async function renderPosts() {
    try {
        const response = await fetch("http://localhost:8080/api/posts");
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        const posts = await response.json();
        console.log("Fetched posts:", posts);
    
        const postsContainer = document.getElementById('postFeed');
    
        if (postsContainer) {
          posts.forEach(post => {
            const postDiv = document.createElement('div');
            postDiv.classList.add('post');
    
            const titleElement = document.createElement('h3');
            titleElement.textContent = post.title;
    
            const contentElement = document.createElement('p');
            contentElement.textContent = post.content;
    
            const createdAtElement = document.createElement('p');
            createdAtElement.classList.add('created-at');
            createdAtElement.textContent = `Created At: ${getTimeAgo(post.created_at)}`;
    
            const updatedAtElement = document.createElement('p');
            updatedAtElement.classList.add('updated-at');
            updatedAtElement.textContent = `Updated At: ${new Date(post.updated_at).toLocaleString()}`;
    
            postDiv.appendChild(titleElement);
            postDiv.appendChild(contentElement);
            postDiv.appendChild(createdAtElement);
            postDiv.appendChild(updatedAtElement);
    
            if (post.image_url) { // Check if image_url exists and is not empty
              const imageElement = document.createElement('img');
              imageElement.src = "http://localhost:8080"+post.image_url;
              imageElement.alt = post.title || 'Post Image';
              imageElement.id = "post-image";
              postDiv.appendChild(imageElement);
            }
    
            postsContainer.appendChild(postDiv);
        });
    } else {
          console.error("Error: 'posts-container' element not found in the HTML.");
    }
    
    } catch (error) {
        console.error("Error fetching and displaying posts:", error);
    }
}
document.addEventListener('DOMContentLoaded', renderPosts);
=======
import { AuthManager } from './components/auth.js';
import { PostManager } from './components/post.js';
import { CategoryManager } from './components/category.js';
import { ProfileManager } from './components/profile.js';
import { TrendingManager } from './components/trending.js';
import { StoryManager } from './components/story.js';
import { NavigationManager } from './components/navigation.js';
=======
=======

let forumPosts;
>>>>>>> ff6a136 (feat: add filter through category buttons.)
document.addEventListener("DOMContentLoaded", async () => {
    renderCreatePostSection();
    forumPosts = await fetchForumPosts();
    await renderPosts(forumPosts);
    await renderCategories();
    setupAuthButtons();
    
});
>>>>>>> 180d308 (Refactoring front end files, deleted unnecessary files)





// function to render nav logo
function renderNavLogo() {
    const navLogoContainer = document.getElementById("navLogoContainer");

    if (!navLogoContainer) {
        console.error("Missing #navLogoContainer in index.html");
        return;
    }

    navLogoContainer.innerHTML = `
        <img src="http://localhost:8080/static/pictures/forum-logo.png" alt="Forum" class="nav-logo">
    `;
}

// Ensure the logo is injected when the page loads
document.addEventListener("DOMContentLoaded", () => {
    renderNavLogo();
});


// getTimeAgo() returns the time that has passed (i.e "1 day ago.")
function getTimeAgo(date) {
    const seconds = Math.floor((Date.now() - new Date(date))/1000);

    const timePeriods = {
        year: 365 * 24 * 60 * 60,       // 31536000
        month: 30 * 24 * 60 * 60,       // 2592000
        week: 7 * 24 * 60 * 60,         // 604800
        day: 24 * 60 * 60,              // 86400
        hour: 60 * 60,                  // 3600
        minute: 60,                     // 60
        second: 1                       // 1
      };

    for (const [timePeriod, unitSeconds] of Object.entries(timePeriods)) {
        const periodValue = Math.floor(seconds/unitSeconds);
        if (periodValue >= 1) {
            return `${periodValue} ${timePeriod}${periodValue === 1 ? '': 's'} ago.`;
        }
    }
    return 'Just now.';
}

//Fetch all posts

async function fetchForumPosts() {

    try {
        const response = await fetch("http://localhost:8080/api/posts");
        if (!response.ok) throw new Error("Failed to fetch posts");
        const posts = await response.json();

        return posts;
    } catch (error) {
        console.error("Error fetching posts:", error);
    }

}



// Render Forum Posts
async function renderPosts(posts) {
    

        const postContainer = document.getElementById("postFeed");
        postContainer.innerHTML = "";

        for(const post of posts) {
            const postDiv = document.createElement("div");
            postDiv.classList.add("post-card");
            postDiv.innerHTML = `
                <div class="post-header">
                    <div class="post-author-info">
                        <img class="post-author-img" src="http://localhost:8080${post.avatar_url || '../static/pictures/icon1.png'}" alt="Profile">
                        <span class="post-author-name">${post.username}</span>
                    </div>
                    <span class="post-time">${getTimeAgo(post.created_at)}</span>
                </div>
                <div class="post-content">
                    <div class="post-title">${post.title}</div>
                    <div class="post-image hidden">
                        <img src="http://localhost:8080${post.image_url || ''}" alt="post-image"/>
                    </div>
                    <div class="post-body">${post.content}</div>
                </div>
                <div class="post-actions">
                    <button class="reaction-btn like-btn" data-id="${post.id}"><i class="fas fa-thumbs-up"></i></button>
                    <button class="reaction-btn dislike-btn" data-id="${post.id}"><i class="fas fa-thumbs-down"></i></button>
                    <button class="reaction-btn comment-btn" data-id="${post.id}"><i class="fas fa-comment"></i></button>
                </div>
                <div class="post-comment hidden" data-id="${post.id}">
                    <div class="comments-container">
                        <h4>Comments</h4>
                    </div>              
                </div>
                
            `;

            if (post.image_url) {
                const el = postDiv.querySelector(".post-image");
                el.classList.remove("hidden");
            }
            postContainer.appendChild(postDiv);
        }
        await loadPostsLikes();
        await loadPostsComments();
        await loadCommentsLikes();
    
}
// render create post
function renderCreatePostSection() {
    const createPostContainer = document.getElementById("createPostSection");

    if (!createPostContainer) {
        console.error("Missing #createPostContainer in index.html");
        return;
    }

    createPostContainer.innerHTML = `
        <div class="create-post-box">
            <input type="text" id="postInput" placeholder="What's on your mind?" aria-label="Create a post" />
            <div class="post-options">
                <button class="post-option photo-btn"><i class="fas fa-camera"></i> Photo</button>
                <button class="post-option video-btn"><i class="fas fa-video"></i> Video</button>
                <button class="post-option event-btn"><i class="fas fa-calendar"></i> Event</button>
            </div>
        </div>
    `;

    // Attach event listeners for interactivity
    document.querySelector(".photo-btn").addEventListener("click", () => {
        alert("Photo upload coming soon!");
    });

    document.querySelector(".video-btn").addEventListener("click", () => {
        alert("Video upload feature coming soon!");
    });

    document.querySelector(".event-btn").addEventListener("click", () => {
        alert("Event creation feature coming soon!");
    });
}



<<<<<<< HEAD
// Initialize the application
<<<<<<< HEAD
new App();
>>>>>>> cb8bffe (add frontend sample)
=======
document.addEventListener("DOMContentLoaded", () => {
    const menuItems = document.querySelectorAll('.menu-item');
    const mainContent = document.getElementById('mainContent');
=======
// Fetch & Render Categories
async function renderCategories() {
    try {
        const response = await fetch("http://localhost:8080/api/categories");
        if (!response.ok) throw new Error("Failed to fetch categories");
        const categories = await response.json();
>>>>>>> 180d308 (Refactoring front end files, deleted unnecessary files)

        const categoryContainer = document.getElementById("categoryFilter");
        categoryContainer.innerHTML = `<h3>Categories</h3>
                        <div class="menu-item" category-id="0"><i class="fas fa-tag"></i> All</div>
        `;

        categories.forEach(category => {
            const categoryItem = document.createElement("div");
            categoryItem.classList.add("menu-item");
            categoryItem.setAttribute("category-id", `${category.id}`);
            categoryItem.innerHTML = `<i class="fas fa-tag"></i> ${category.name}`;
            categoryContainer.appendChild(categoryItem);
        });

        const categoryBtns = document.querySelectorAll("#categoryFilter .menu-item");
        let filteredPosts = [];
        categoryBtns.forEach(btn => {
            btn.addEventListener('click', function () {
            let catId = this.getAttribute('category-id');
            if (parseInt(catId)==0){
                filteredPosts = forumPosts;
            } else {
                forumPosts.forEach(post => {
                let postCat = post.category_ids;
                if (postCat.includes(parseInt(catId))) {
                    filteredPosts.push(post);
                }
                });
            }
            
            renderPosts(filteredPosts);
            filteredPosts = [];
            
            });
        });
        
        
    } catch (error) {
        console.error("Error fetching categories:", error);
    }
}

// Setup Authentication UI
async function setupAuthButtons() {
    const navAuth = document.getElementById("navAuth");

    try {
        const response = await fetch("http://localhost:8080/api/user");
        if (response.ok) {
            const user = await response.json();
            navAuth.innerHTML = `<button class="logout-btn">Logout (${user.username})</button>`;
            document.querySelector(".logout-btn").addEventListener("click", logoutUser);
        } else {
            navAuth.innerHTML = `
                <button class="login-btn">Login</button>
                <button class="signup-btn">Sign Up</button>
            `;
            document.querySelector(".login-btn").addEventListener("click", showLoginModal);
            document.querySelector(".signup-btn").addEventListener("click", showSignupModal);
        }
    } catch (error) {
        console.error("Error checking authentication:", error);
        navAuth.innerHTML = `
            <button class="login-btn">Login</button>
            <button class="signup-btn">Sign Up</button>
        `;
    }
}


// Logout Functionality
async function logoutUser() {
    try {
        await fetch("http://localhost:8080/api/logout", { method: "POST" });
        location.reload();
    } catch (error) {
        console.error("Error logging out:", error);
    }
}

// Show Login Modal
function showLoginModal() {
    document.getElementById("authModal").classList.add("show");
}

document.addEventListener("click", async (event) => {
    const likeBtn = event.target.closest(".like-btn");
    const dislikeBtn = event.target.closest(".dislike-btn");
    const commentBtn = event.target.closest(".comment-btn");

    if (likeBtn) {
        const postID = likeBtn.dataset.id;
        const response = await fetch(`http://localhost:8080/api/likes/toggle`, {
            method: "POST",
            body: JSON.stringify({ post_id: parseInt(postID), type: "like" }),
            headers: { "Content-Type": "application/json" }
        });
        if (!response.ok){
            alert("User not logged in");
        }
        await loadPostsLikes();
        return; // prevent double-handling
    }

    if (dislikeBtn) {
        const postID = dislikeBtn.dataset.id;
        const response = await fetch(`http://localhost:8080/api/likes/toggle`, {
            method: "POST",
            body: JSON.stringify({ post_id: parseInt(postID), type: "dislike" }),
            headers: { "Content-Type": "application/json" }
        });
        if (!response.ok){
            alert("User not logged in");
        }
        await loadPostsLikes();
        return;
    }

    if (commentBtn) {
        const postId = commentBtn.dataset.id;
        const commentSection = document.querySelector(`.post-comment[data-id="${postId}"]`);
        if (commentSection) {
            commentSection.classList.toggle('hidden');
        }
    }
});
<<<<<<< HEAD
<<<<<<< HEAD
new App();
<<<<<<< HEAD
>>>>>>> 6b85c40 (backend connection)
=======
>>>>>>> 57e8d95 (feat: add section body)
=======
>>>>>>> ef11096 (Key Improvements Confirmed)
=======



// load post likes & dislikes

async function loadPostsLikes() {
    const reactionBtns = document.querySelectorAll(".reaction-btn");

    for (const btn of reactionBtns) {
        const postId = btn.getAttribute('data-id'); 
        try {
            const response = await fetch(`http://localhost:8080/api/likes/reactions?post_id=${postId}`); 
            if (!response.ok) {
                throw new Error(`HTTP error! Status: ${response.status}`);
            }

            const result = await response.json();

            if (btn.classList.contains('like-btn')) {
                // Optional: similar dynamic span logic for likes
                let span = btn.querySelector(".like-count");
                if (!span) {
                    span = document.createElement("span");
                    span.className = "like-count";
                    btn.appendChild(span);
                }
                span.textContent = `${result.likes === 0 ? '' : result.likes + ' '}Likes`;
            }

            if (btn.classList.contains('dislike-btn')) {
                let span = btn.querySelector(".dislike-count");
                if (!span) {
                    span = document.createElement("span");
                    span.className = "dislike-count";
                    btn.appendChild(span);
                }
                span.textContent = `${result.dislikes === 0 ? '' : result.dislikes + ' '}Dislikes`;
            }

        } catch (error) {
            console.log(error);
        }
    }
}
<<<<<<< HEAD
    
>>>>>>> efb9d0b (feat: add likes and dislike counts on posts.)
=======




// load comments

async function loadPostsComments() {

    const commentBtns = document.querySelectorAll(".comment-btn");

    for (const btn of commentBtns) {
        const postId = btn.getAttribute('data-id'); 
        try {
            const response = await fetch(`http://localhost:8080/api/comments/get?post_id=${postId}`); 
            if (!response.ok) {
                throw new Error(`HTTP error! Status: ${response.status}`);
            }


            const result = await response.json();

            btn.insertAdjacentHTML("beforeend", ` ${result.length} Comments`);

            const commentSection = document.querySelector(`.post-card .post-comment[data-id="${postId}"] .comments-container`);


            for (const comment of result) {
                const commentItem = document.createElement('div');
                commentItem.classList.add('comment');
                commentItem.innerHTML = `
                    <div class="comment-avatar">
                        <img class="post-author-img" src="http://localhost:8080${comment.avatar_url}" />
                    </div>
                    <div class="comment-details">
                        <p class="comment-content"> <strong>${comment.username}:</strong> ${comment.content} </p>
                        <div class="comment-footer">
                            <div class="comment-actions">
                                <button class="reaction-btn comment-like-btn" data-id="${comment.id}"><i class="fas fa-thumbs-up"></i></button>
                                <button class="reaction-btn comment-dislike-btn"data-id="${comment.id}"><i class="fas fa-thumbs-down"></i></button>
                                <button class="reaction-btn comment-comment-btn" data-id="${comment.id}"><i class="fas fa-comment"></i></button>
                            </div>
                            <p class="comment-time">${getTimeAgo(comment.created_at)}</p>
                        </div>
                    </div>
                `;
                commentSection.appendChild(commentItem);
            }

            const userComment = document.querySelector(`.post-card .post-comment[data-id="${postId}"]`);

            
            const commentBox = document.createElement('div');
            commentBox.classList.add('comment-box');
            commentBox.innerHTML = `
                <form class="comment-box-form">
                    <textarea type="text" placeholder="Write comment..." col="30" rows="1" required autocomplete="off"></textarea>
                    <button type="submit">send</button>
                </form>
            `;

            userComment.appendChild(commentBox);

            
        } catch (error) {
            console.log(error);
        }
    }
}
<<<<<<< HEAD
    
>>>>>>> f177395 (feat: show number of comments on the post.)
=======

async function fetchOwner(Oid) {
    try {
        const response = await fetch(`http://localhost:8080/api/owner?user_id=${Oid}`); 
        if (!response.ok) {
            throw new Error(`HTTP error! Status: ${response.status}`);
        }
        const Ownresult = await response.json();
        return Ownresult;
} catch (error) {
    console.log(error);
}
}

    
<<<<<<< HEAD
>>>>>>> c961f68 (Created fetchOwner function to render username against the comments)
=======


// comments reactions
async function loadCommentsLikes() {

    const reactionBtns = document.querySelectorAll(".comment-actions .reaction-btn");

    for (const btn of reactionBtns) {
        const commentId = btn.getAttribute('data-id'); 
        try {
            const response = await fetch(`http://localhost:8080/api/likes/reactions?comment_id=${commentId}`); 
            if (!response.ok) {
                throw new Error(`HTTP error! Status: ${response.status}`);
            }

            const result = await response.json();

            if (btn.classList.contains('comment-like-btn')) {
                btn.insertAdjacentHTML("beforeend", ` ${result.likes === 0 ? '' : result.likes}`);
            }
            if (btn.classList.contains('comment-dislike-btn')) {
                btn.insertAdjacentHTML("beforeend", ` ${result.dislikes === 0 ? '' : result.dislikes}`);
            }
            
        } catch (error) {
            console.log(error);
        }
    }
}
>>>>>>> fd443fb (feat: showing dislikes and likes for comments.)
