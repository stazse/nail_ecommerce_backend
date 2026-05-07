const state = {
    token: null
}

const mutations = {
    SET_TOKEN(state, token) {
        state.token = token
    }
}

const actions = {
    async register({ commit }, data) {
        try {
            const response = await register(data)
            if (response.data.message === 'Registration successful') {
                // 这里可以处理注册成功后的逻辑，如登录
            }
        } catch (error) {
            console.error('Register error:', error)
        }
    },
    async login({ commit }, data) {
        try {
            const response = await login(data)
            if (response.data.message === 'Login successful') {
                // 假设登录成功返回token，设置到state
                commit('SET_TOKEN', response.data.token)
            }
        } catch (error) {
            console.error('Login error:', error)
        }
    }
}

export default {
    namespaced: true,
    state,
    mutations,
    actions
}