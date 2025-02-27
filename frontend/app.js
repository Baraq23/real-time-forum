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

class App {
    constructor() {
        this.authManager = new AuthManager();
        this.postManager = new PostManager();
        this.categoryManager = new CategoryManager();
        this.profileManager = new ProfileManager();
        this.trendingManager = new TrendingManager();
        this.storyManager = new StoryManager();
        this.navigationManager = new NavigationManager(this.postManager);
        
        this.init();
    }

    init() {
        // Initialize all managers
        this.authManager.init();
        this.postManager.init();
        this.categoryManager.init();
        this.profileManager.init();
        this.trendingManager.init();
        this.storyManager.init();
        this.navigationManager.init();
        
        // Setup global event listeners
        this.setupEventListeners();
    }

    setupEventListeners() {
        // Close modals when clicking outside
        window.addEventListener('click', (e) => {
            if (e.target.classList.contains('modal')) {
                e.target.classList.add('hidden');
            }
        });

        // Close buttons in modals
        document.querySelectorAll('.close').forEach(button => {
            button.addEventListener('click', () => {
                button.closest('.modal').classList.add('hidden');
            });
        });

        // Search functionality
        const searchInput = document.getElementById('searchInput');
        searchInput.addEventListener('input', (e) => {
            this.handleSearch(e.target.value);
        });
    }

    handleSearch(query) {
        if (query.length > 2) {
            // Filter posts by search query
            this.postManager.filterBySearch(query);
        } else {
            // Reset to normal view
            this.postManager.resetFilter();
        }
    }
}

// Initialize the application
new App();
>>>>>>> cb8bffe (add frontend sample)
