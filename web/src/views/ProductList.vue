<template>
    <div>
        <el-table :data="products">
            <el-table-column prop="name" label="Name"></el-table-column>
            <el-table-column prop="price" label="Price"></el-table-column>
            <el-table-column prop="stock" label="Stock"></el-table-column>
        </el-table>
    </div>
</template>

<script>
import { getProducts } from '@/api/product'

export default {
    data() {
        return {
            products: []
        }
    },
    async created() {
        try {
            const response = await getProducts()
            this.products = response.data
        } catch (error) {
            console.error('Failed to fetch products:', error)
        }
    }
}
</script>