<template>
    <div>
        <el-form ref="form" :model="form" label-width="80px">
            <el-form-item label="Username">
                <el-input v-model="form.username"></el-input>
            </el-form-item>
            <el-form-item label="Password">
                <el-input v-model="form.password" type="password"></el-input>
            </el-form-item>
            <el-form-item>
                <el-button type="primary" @click="register">Register</el-button>
            </el-form-item>
        </el-form>
    </div>
</template>

<script>
import { register } from '@/api/user'
import { mapActions } from 'vuex'

export default {
    data() {
        return {
            form: {
                username: '',
                password: ''
            }
        }
    },
    methods: {
      ...mapActions('user', ['register'])
    }
}
</script>