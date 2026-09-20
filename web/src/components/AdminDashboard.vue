<template>
  <div v-loading="loading" class="analytics-dashboard">
    <div class="dashboard-heading">
      <div>
        <h2>经营概览</h2>
        <p>
          上架商品 {{ dashboard.productCount }} 件 · 用户 {{ dashboard.userCount }} 人 ·
          累计订单 {{ dashboard.orderCount }} 笔
        </p>
      </div>
      <el-radio-group v-model="days" size="small" @change="loadDashboard">
        <el-radio-button :value="7">近 7 天</el-radio-button>
        <el-radio-button :value="30">近 30 天</el-radio-button>
      </el-radio-group>
    </div>

    <div class="analytics-cards">
      <div class="analytics-card sales-card">
        <span class="card-icon">¥</span>
        <div>
          <div class="card-label">今日销售额</div>
          <div class="card-value">¥{{ formatMoney(dashboard.todaySales) }}</div>
          <div class="card-note">已排除取消订单</div>
        </div>
      </div>
      <div class="analytics-card orders-card">
        <span class="card-icon">单</span>
        <div>
          <div class="card-label">今日订单</div>
          <div class="card-value">{{ dashboard.todayOrderCount }}</div>
          <div class="card-note">今日创建的全部订单</div>
        </div>
      </div>
      <div class="analytics-card pending-card">
        <span class="card-icon">待</span>
        <div>
          <div class="card-label">待处理订单</div>
          <div class="card-value">{{ dashboard.pendingOrderCount }}</div>
          <div class="card-note">需要尽快确认发货</div>
        </div>
      </div>
      <div class="analytics-card stock-card">
        <span class="card-icon">库</span>
        <div>
          <div class="card-label">低库存商品</div>
          <div class="card-value">{{ dashboard.lowStockCount }}</div>
          <div class="card-note">库存不高于 10 件</div>
        </div>
      </div>
    </div>

    <div class="analytics-grid">
      <section class="chart-panel trend-panel">
        <div class="panel-heading">
          <div><h3>销售与订单趋势</h3><p>有效订单销售额及订单数量</p></div>
        </div>
        <div ref="trendChartRef" class="chart chart-large"></div>
      </section>

      <section class="chart-panel">
        <div class="panel-heading">
          <div><h3>订单状态分布</h3><p>全部历史订单</p></div>
        </div>
        <div ref="statusChartRef" class="chart"></div>
      </section>

      <section class="chart-panel">
        <div class="panel-heading">
          <div><h3>热销商品 TOP 5</h3><p>按有效订单销量排序</p></div>
        </div>
        <div ref="topChartRef" class="chart"></div>
      </section>

      <section class="chart-panel stock-panel">
        <div class="panel-heading">
          <div><h3>库存预警</h3><p>优先处理缺货和低库存商品</p></div>
        </div>
        <el-empty v-if="dashboard.lowStockProducts.length === 0" description="当前没有低库存商品" :image-size="72" />
        <div v-else class="stock-list">
          <div v-for="product in dashboard.lowStockProducts" :key="product.id" class="stock-row">
            <img v-if="product.imageUrl" :src="product.imageUrl" :alt="product.name" />
            <div v-else class="stock-placeholder">无图</div>
            <span class="stock-name">{{ product.name }}</span>
            <el-progress
              :percentage="Math.max(0, Math.min(100, product.stock * 10))"
              :show-text="false"
              :status="product.stock === 0 ? 'exception' : product.stock <= 5 ? 'warning' : 'success'"
            />
            <el-tag :type="product.stock === 0 ? 'danger' : 'warning'" size="small">
              {{ product.stock === 0 ? '缺货' : `剩余 ${product.stock} 件` }}
            </el-tag>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { BarChart, LineChart, PieChart } from 'echarts/charts'
import {
  GridComponent,
  LegendComponent,
  TooltipComponent
} from 'echarts/components'
import { init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { getDashboardStats } from '@/api/user'

use([LineChart, BarChart, PieChart, GridComponent, LegendComponent, TooltipComponent, CanvasRenderer])

const days = ref(7)
const loading = ref(false)
const trendChartRef = ref(null)
const statusChartRef = ref(null)
const topChartRef = ref(null)
const dashboard = ref({
  productCount: 0,
  userCount: 0,
  orderCount: 0,
  todayOrderCount: 0,
  todaySales: 0,
  pendingOrderCount: 0,
  lowStockCount: 0,
  trend: [],
  statusDistribution: [],
  topProducts: [],
  lowStockProducts: []
})

let trendChart
let statusChart
let topChart

const statusLabels = {
  pending: '待处理',
  shipped: '已发货',
  completed: '已完成',
  cancelled: '已取消'
}

onMounted(() => {
  loadDashboard()
  window.addEventListener('resize', resizeCharts)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', resizeCharts)
  trendChart?.dispose()
  statusChart?.dispose()
  topChart?.dispose()
})

async function loadDashboard() {
  loading.value = true
  try {
    const res = await getDashboardStats({ days: days.value })
    if (res.code === 0) {
      dashboard.value = {
        ...dashboard.value,
        ...res.data,
        trend: res.data?.trend || [],
        statusDistribution: res.data?.statusDistribution || [],
        topProducts: res.data?.topProducts || [],
        lowStockProducts: res.data?.lowStockProducts || []
      }
      await nextTick()
      renderCharts()
    }
  } finally {
    loading.value = false
  }
}

function renderCharts() {
  if (trendChartRef.value) trendChart ||= init(trendChartRef.value)
  if (statusChartRef.value) statusChart ||= init(statusChartRef.value)
  if (topChartRef.value) topChart ||= init(topChartRef.value)

  const trend = dashboard.value.trend
  trendChart?.setOption({
    color: ['#c94f7c', '#7567a8'],
    tooltip: { trigger: 'axis' },
    legend: { data: ['销售额', '订单数'], top: 0 },
    grid: { left: 24, right: 26, top: 44, bottom: 8, containLabel: true },
    xAxis: {
      type: 'category',
      boundaryGap: true,
      data: trend.map(item => item.date.slice(5)),
      axisLine: { lineStyle: { color: '#e8dde2' } }
    },
    yAxis: [
      {
        type: 'value',
        name: '销售额（元）',
        splitLine: { lineStyle: { color: '#f0e7eb' } }
      },
      {
        type: 'value',
        name: '订单数',
        minInterval: 1,
        splitLine: { show: false }
      }
    ],
    series: [
      {
        name: '销售额',
        type: 'line',
        smooth: true,
        symbolSize: 7,
        data: trend.map(item => Number(item.sales || 0).toFixed(2)),
        lineStyle: { width: 3 },
        areaStyle: { color: 'rgba(201, 79, 124, 0.13)' }
      },
      {
        name: '订单数',
        type: 'bar',
        yAxisIndex: 1,
        barMaxWidth: 24,
        data: trend.map(item => item.orders)
      }
    ]
  }, true)

  statusChart?.setOption({
    color: ['#d99655', '#7567a8', '#719678', '#b5a8ae'],
    tooltip: { trigger: 'item', formatter: '{b}：{c} 笔（{d}%）' },
    legend: { bottom: 0 },
    series: [{
      type: 'pie',
      radius: ['48%', '70%'],
      center: ['50%', '44%'],
      avoidLabelOverlap: true,
      itemStyle: { borderColor: '#fff', borderWidth: 3, borderRadius: 6 },
      label: { formatter: '{b}\n{c} 笔' },
      data: dashboard.value.statusDistribution.map(item => ({
        name: statusLabels[item.status] || item.status,
        value: item.count
      }))
    }]
  }, true)

  const topProducts = dashboard.value.topProducts
  topChart?.setOption({
    color: ['#c94f7c'],
    grid: { left: 12, right: 28, top: 12, bottom: 10, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: params => {
        const item = topProducts[params[0]?.dataIndex]
        return item ? `${item.name}<br/>销量：${item.quantity} 件<br/>销售额：¥${formatMoney(item.sales)}` : ''
      }
    },
    xAxis: { type: 'value', minInterval: 1, splitLine: { lineStyle: { color: '#f0e7eb' } } },
    yAxis: {
      type: 'category',
      inverse: true,
      data: topProducts.map(item => item.name),
      axisLabel: { width: 110, overflow: 'truncate' }
    },
    series: [{
      type: 'bar',
      barMaxWidth: 22,
      data: topProducts.map(item => item.quantity),
      label: { show: true, position: 'right', formatter: '{c} 件' },
      itemStyle: { borderRadius: [0, 5, 5, 0] }
    }]
  }, true)
}

function resizeCharts() {
  trendChart?.resize()
  statusChart?.resize()
  topChart?.resize()
}

function formatMoney(value) {
  return Number(value || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}
</script>

<style scoped>
.analytics-dashboard { min-height: 500px; }
.dashboard-heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 20px; margin-bottom: 18px; }
.dashboard-heading h2 { color: #3c2933; font: 500 21px Georgia, 'Times New Roman', serif; margin-bottom: 6px; }
.dashboard-heading p, .panel-heading p { color: #9b8992; font-size: 13px; }
.analytics-cards { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; margin-bottom: 16px; }
.analytics-card { display: flex; align-items: center; gap: 14px; min-height: 116px; padding: 20px; background: rgba(255,255,255,.9); border-radius: 16px; border: 1px solid rgba(86,43,60,.08); box-shadow: 0 12px 32px rgba(70,39,53,.05); transition: transform .2s ease, box-shadow .2s ease; }
.analytics-card:hover { transform: translateY(-2px); box-shadow: 0 18px 38px rgba(70,39,53,.085); }
.card-icon { display: flex; align-items: center; justify-content: center; width: 48px; height: 48px; border-radius: 14px; color: #fff; font-size: 20px; font-weight: 700; flex-shrink: 0; }
.sales-card .card-icon { background: linear-gradient(135deg, #df85a6, #b83f6d); }
.orders-card .card-icon { background: linear-gradient(135deg, #9a8fc8, #675794); }
.pending-card .card-icon { background: linear-gradient(135deg, #e8bd83, #c98545); }
.stock-card .card-icon { background: linear-gradient(135deg, #d98d91, #b85d66); }
.card-label { color: #806f77; font-size: 13px; }
.card-value { margin: 7px 0; color: #3c2933; font: 600 25px Georgia, 'Times New Roman', serif; line-height: 1; }
.card-note { color: #b0a0a7; font-size: 11px; }
.analytics-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px; }
.chart-panel { min-width: 0; padding: 20px; background: rgba(255,255,255,.9); border: 1px solid rgba(86,43,60,.08); border-radius: 16px; box-shadow: 0 12px 32px rgba(70,39,53,.05); }
.trend-panel, .stock-panel { grid-column: 1 / -1; }
.panel-heading { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 8px; }
.panel-heading h3 { margin-bottom: 5px; color: #49333e; font-size: 16px; }
.chart { width: 100%; height: 300px; }
.chart-large { height: 330px; }
.stock-list { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 20px; margin-top: 14px; }
.stock-row { display: grid; grid-template-columns: 42px minmax(100px, 1fr) minmax(90px, 140px) 82px; align-items: center; gap: 12px; padding: 10px; border: 1px solid #f0e7eb; border-radius: 10px; background: #fffbfc; }
.stock-row img, .stock-placeholder { width: 42px; height: 42px; border-radius: 5px; object-fit: cover; }
.stock-placeholder { display: flex; align-items: center; justify-content: center; background: #f0f2f5; color: #a8abb2; font-size: 10px; }
.stock-name { overflow: hidden; color: #303133; font-size: 13px; text-overflow: ellipsis; white-space: nowrap; }

@media (max-width: 1100px) {
  .analytics-cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .stock-list { grid-template-columns: 1fr; }
}

@media (max-width: 760px) {
  .dashboard-heading { flex-direction: column; }
  .analytics-cards, .analytics-grid { grid-template-columns: 1fr; }
  .trend-panel, .stock-panel { grid-column: auto; }
  .stock-row { grid-template-columns: 42px 1fr 80px; }
  .stock-row :deep(.el-progress) { display: none; }
}
</style>
