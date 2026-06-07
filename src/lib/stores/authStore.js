import { writable } from 'svelte/store';

function createAuthStore() {
    const { subscribe, set, update } = writable({
        isAuthenticated: false,
        user: null,
        token: null
    });

    return {
        subscribe,
        init: () => {
            if (typeof window !== 'undefined') {
                const token = localStorage.getItem('token');
                const userStr = localStorage.getItem('user');
                if (token && userStr) {
                    try {
                        const user = JSON.parse(userStr);
                        set({ isAuthenticated: true, user, token });
                    } catch (e) {
                        localStorage.removeItem('token');
                        localStorage.removeItem('user');
                    }
                }
            }
        },
        login: (token, user) => {
            if (typeof window !== 'undefined') {
                localStorage.setItem('token', token);
                localStorage.setItem('user', JSON.stringify(user));
            }
            set({ isAuthenticated: true, user, token });
        },
        logout: () => {
            if (typeof window !== 'undefined') {
                localStorage.removeItem('token');
                localStorage.removeItem('user');
            }
            set({ isAuthenticated: false, user: null, token: null });
        }
    };
}

export const authStore = createAuthStore();
