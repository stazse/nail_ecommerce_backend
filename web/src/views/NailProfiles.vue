<template>
  <div class="profiles-page">
    <header class="page-heading">
      <div>
        <span>NAIL FIT PROFILE</span>
        <h1>我的甲型档案</h1>
        <p>保存一次十指尺寸，多款设计都可以重复使用</p>
      </div>
      <div class="heading-actions">
        <el-button round @click="tutorialVisible = true">不会测量？</el-button>
        <el-button type="primary" round @click="openCreate">+ 新建档案</el-button>
      </div>
    </header>

    <section class="measurement-notice">
      <span class="notice-mark">⌒</span>
      <div><strong>尺寸和成品长度是两件事</strong><p>这里记录的是甲面最宽处的弧形宽度；短款、中款、长款会在选择每一款商品时单独设置。</p></div>
      <button type="button" @click="tutorialVisible = true">查看测量步骤 →</button>
    </section>

    <div v-loading="loading" class="profiles-content">
      <div v-if="!loading && profiles.length === 0" class="empty-state">
        <div class="empty-icon">10</div>
        <h2>还没有尺寸档案</h2>
        <p>可以先建立标准尺码，也可以精确填写左右手十指宽度。</p>
        <el-button type="primary" round @click="openCreate">创建第一份档案</el-button>
      </div>

      <div v-else class="profile-grid">
        <article v-for="profile in profiles" :key="profile.id" class="profile-card">
          <header>
            <div>
              <div class="profile-title">
                <h2>{{ profile.name }}</h2>
                <span v-if="profile.is_default">默认</span>
              </div>
              <p>{{ methodText(profile.measurement_method) }}</p>
            </div>
            <el-tag :type="reviewType(profile.review_status)" round>{{ reviewText(profile.review_status) }}</el-tag>
          </header>

          <div v-if="profile.measurement_method === 'standard_size'" class="standard-size">
            <small>标准尺码</small><strong>{{ profile.standard_size }}</strong>
          </div>
          <div v-else class="finger-table">
            <div class="finger-head"><span>手指</span><span>左手</span><span>右手</span></div>
            <div v-for="finger in fingers" :key="finger.code">
              <strong>{{ finger.label }}</strong>
              <span>{{ widthText(profile, 'left', finger.code) }}</span>
              <span>{{ widthText(profile, 'right', finger.code) }}</span>
            </div>
          </div>

          <div v-if="profile.review_note" class="review-note">审核备注：{{ profile.review_note }}</div>
          <div v-if="profile.images?.length" class="measurement-images">
            <el-image
              v-for="image in profile.images"
              :key="image.ID"
              :src="image.image_url"
              :preview-src-list="profile.images.map(item => item.image_url)"
              fit="cover"
            />
          </div>

          <footer>
            <el-upload
              :show-file-list="false"
              accept="image/jpeg,image/png,image/webp"
              :http-request="options => uploadMeasurement(profile, options)"
            >
              <el-button size="small" text>上传测量图</el-button>
            </el-upload>
            <span class="footer-spacer"></span>
            <el-button size="small" @click="openEdit(profile)">编辑</el-button>
            <el-button size="small" type="danger" plain @click="removeProfile(profile)">删除</el-button>
          </footer>
        </article>
      </div>
    </div>

    <el-dialog v-model="editorVisible" :title="editingId ? '编辑尺寸档案' : '新建尺寸档案'" width="min(720px, 94vw)" destroy-on-close>
      <el-form label-position="top">
        <div class="form-grid">
          <el-form-item label="档案名称">
            <el-input v-model="form.name" maxlength="80" placeholder="例如：我的常用尺寸" />
          </el-form-item>
          <el-form-item label="测量方式">
            <el-select v-model="form.measurement_method" style="width:100%">
              <el-option label="软尺精确测量" value="soft_tape" />
              <el-option label="照片辅助确认" value="photo_assist" />
              <el-option label="尺寸试片" value="sizing_kit" />
              <el-option label="标准尺码" value="standard_size" />
            </el-select>
          </el-form-item>
        </div>

        <el-form-item v-if="form.measurement_method === 'standard_size'" label="标准尺码">
          <el-radio-group v-model="form.standard_size">
            <el-radio-button v-for="size in ['XS', 'S', 'M', 'L']" :key="size" :value="size">{{ size }}</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-else>
          <div class="measurement-heading">
            <div><strong>十指甲面宽度</strong><p>单位为 mm，请沿甲面弧度测量最宽处</p></div>
            <el-button text type="primary" @click="copyLeftToRight">左右手相同</el-button>
          </div>
          <div class="measurement-form">
            <div class="measurement-form-head"><span>手指</span><span>左手</span><span>右手</span></div>
            <div v-for="finger in fingers" :key="finger.code" class="measurement-form-row">
              <strong>{{ finger.label }}</strong>
              <el-input-number v-model="form.measurements.left[finger.code]" :min="4" :max="30" :precision="1" :step="0.1" controls-position="right" />
              <el-input-number v-model="form.measurements.right[finger.code]" :min="4" :max="30" :precision="1" :step="0.1" controls-position="right" />
            </div>
          </div>
        </template>

        <el-checkbox v-model="form.is_default">设为默认尺寸档案</el-checkbox>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveProfile">保存档案</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="tutorialVisible" title="软尺测量教程" width="min(820px, 94vw)">
      <div class="tutorial-intro">
        <strong>测量甲面最宽处的弧形宽度</strong>
        <p>请保持裸甲，软尺紧贴甲面弧度。最终读数统一使用毫米。</p>
      </div>
      <div class="tutorial-grid">
        <div><i>01</i><span class="tutorial-nail bare"></span><strong>保持裸甲</strong><p>清洁甲面，不带甲油或甲油胶。</p></div>
        <div><i>02</i><span class="tutorial-nail tape"></span><strong>找到最宽处</strong><p>将软尺横向覆盖甲面最宽位置。</p></div>
        <div><i>03</i><span class="tutorial-nail curve"></span><strong>贴合弧度</strong><p>从左侧边缘开始，紧贴甲面弧度。</p></div>
        <div><i>04</i><span class="tutorial-nail read"></span><strong>读取毫米数</strong><p>在右侧边缘读数，并重复测量两次。</p></div>
      </div>
      <div class="tutorial-tip">左右手可能不同，请分别测量十根手指。普通照片会受角度影响，照片只用于人工辅助确认。</div>
      <template #footer><el-button type="primary" round @click="tutorialVisible = false; openCreate()">我知道了，开始测量</el-button></template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createNailProfile,
  deleteNailProfile,
  getNailProfiles,
  updateNailProfile,
  uploadNailProfileImage
} from '@/api/customization'

const route = useRoute()
const profiles = ref([])
const loading = ref(false)
const saving = ref(false)
const editorVisible = ref(false)
const tutorialVisible = ref(false)
const editingId = ref(null)
const fingers = [
  { code: 'thumb', label: '大拇指' },
  { code: 'index', label: '食指' },
  { code: 'middle', label: '中指' },
  { code: 'ring', label: '无名指' },
  { code: 'pinky', label: '小拇指' }
]

const emptyMeasurements = () => ({
  left: Object.fromEntries(fingers.map(item => [item.code, 10])),
  right: Object.fromEntries(fingers.map(item => [item.code, 10]))
})
const form = reactive({
  name: '',
  measurement_method: 'soft_tape',
  standard_size: 'M',
  is_default: false,
  measurements: emptyMeasurements()
})

onMounted(async () => {
  await loadProfiles()
  if (route.query.create === '1') openCreate()
})

async function loadProfiles() {
  loading.value = true
  try {
    const res = await getNailProfiles()
    if (res.code === 0) profiles.value = res.data?.list || []
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.name = ''
  form.measurement_method = 'soft_tape'
  form.standard_size = 'M'
  form.is_default = profiles.value.length === 0
  form.measurements = emptyMeasurements()
}

function openCreate() {
  resetForm()
  editingId.value = null
  editorVisible.value = true
}

function openEdit(profile) {
  resetForm()
  editingId.value = profile.id
  form.name = profile.name
  form.measurement_method = profile.measurement_method
  form.standard_size = profile.standard_size || 'M'
  form.is_default = profile.is_default
  for (const item of profile.fingers || []) {
    if (form.measurements[item.hand]?.[item.finger] !== undefined) {
      form.measurements[item.hand][item.finger] = item.width_tenths_mm / 10
    }
  }
  editorVisible.value = true
}

function copyLeftToRight() {
  for (const finger of fingers) form.measurements.right[finger.code] = form.measurements.left[finger.code]
}

function profilePayload() {
  const payload = {
    name: form.name.trim(),
    measurement_method: form.measurement_method,
    standard_size: form.measurement_method === 'standard_size' ? form.standard_size : '',
    is_default: form.is_default,
    fingers: []
  }
  if (form.measurement_method !== 'standard_size') {
    for (const hand of ['left', 'right']) {
      for (const finger of fingers) {
        payload.fingers.push({
          hand,
          finger: finger.code,
          width_tenths_mm: Math.round(Number(form.measurements[hand][finger.code]) * 10)
        })
      }
    }
  }
  return payload
}

async function saveProfile() {
  if (!form.name.trim()) {
    ElMessage.warning('请输入档案名称')
    return
  }
  saving.value = true
  try {
    const payload = profilePayload()
    const res = editingId.value
      ? await updateNailProfile(editingId.value, payload)
      : await createNailProfile(payload)
    if (res.code === 0) {
      ElMessage.success(editingId.value ? '尺寸档案已更新' : '尺寸档案已创建')
      editorVisible.value = false
      await loadProfiles()
    }
  } finally {
    saving.value = false
  }
}

async function removeProfile(profile) {
  try {
    await ElMessageBox.confirm(`确定删除“${profile.name}”吗？`, '删除尺寸档案', { type: 'warning' })
    const res = await deleteNailProfile(profile.id)
    if (res.code === 0) {
      ElMessage.success('尺寸档案已删除')
      await loadProfiles()
    }
  } catch {}
}

async function uploadMeasurement(profile, options) {
  const formData = new FormData()
  formData.append('image', options.file)
  try {
    const res = await uploadNailProfileImage(profile.id, formData)
    if (res.code === 0) {
      ElMessage.success('测量图片已上传')
      await loadProfiles()
    }
  } finally {
    options.onSuccess?.()
  }
}

function widthText(profile, hand, finger) {
  const item = profile.fingers?.find(value => value.hand === hand && value.finger === finger)
  return item ? `${(item.width_tenths_mm / 10).toFixed(1)} mm` : '-'
}

function methodText(method) {
  return { standard_size: '标准尺码', soft_tape: '软尺精确测量', sizing_kit: '尺寸试片', photo_assist: '照片辅助确认' }[method] || method
}

function reviewText(status) {
  return '已保存'
}

function reviewType(status) {
  return 'success'
}
</script>

<style scoped>
.profiles-page { max-width: 1120px; min-height: 650px; margin: 0 auto; padding: 54px 24px 70px; }
.page-heading { display: flex; align-items: flex-end; justify-content: space-between; gap: 24px; margin-bottom: 26px; }
.page-heading span { color: var(--brand-primary); font-size: 10px; font-weight: 800; letter-spacing: .2em; }
.page-heading h1 { margin-top: 7px; color: var(--brand-deep); font: 500 40px Georgia, "Songti SC", serif; }
.page-heading p { margin-top: 7px; color: #9b8991; font-size: 13px; }
.heading-actions { display: flex; gap: 10px; }
.measurement-notice { display: flex; align-items: center; gap: 16px; margin-bottom: 22px; padding: 18px 22px; border: 1px solid #ead9df; border-radius: 18px; background: linear-gradient(135deg, #fff9fb, #f8e8ee); }
.notice-mark { display: grid; place-items: center; width: 42px; height: 42px; flex-shrink: 0; border-radius: 50%; color: #fff; background: var(--brand-primary); font-size: 23px; }
.measurement-notice > div { flex: 1; }
.measurement-notice strong { color: var(--brand-deep); font-size: 13px; }
.measurement-notice p { margin-top: 4px; color: #8e7982; font-size: 11px; line-height: 1.6; }
.measurement-notice button { border: 0; color: var(--brand-primary); background: transparent; font-size: 11px; font-weight: 700; cursor: pointer; }
.profiles-content { min-height: 300px; }
.profile-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 18px; }
.profile-card { padding: 24px; border: 1px solid var(--line); border-radius: 20px; background: #fff; box-shadow: var(--shadow-sm); }
.profile-card > header { display: flex; align-items: flex-start; justify-content: space-between; gap: 15px; }
.profile-title { display: flex; align-items: center; gap: 8px; }
.profile-title h2 { color: var(--brand-deep); font-size: 18px; }
.profile-title span { padding: 3px 7px; border-radius: 999px; color: #fff; background: var(--brand-primary); font-size: 8px; }
.profile-card header p { margin-top: 5px; color: #a08d95; font-size: 10px; }
.standard-size { min-height: 190px; margin-top: 20px; display: flex; flex-direction: column; align-items: center; justify-content: center; border-radius: 15px; background: #fbf5f7; }
.standard-size small { color: #a28e97; font-size: 10px; }
.standard-size strong { margin-top: 7px; color: var(--brand-primary); font: 48px Georgia, serif; }
.finger-table { margin-top: 20px; overflow: hidden; border: 1px solid var(--line); border-radius: 12px; }
.finger-table > div { display: grid; grid-template-columns: 1fr 1fr 1fr; }
.finger-table > div + div { border-top: 1px solid var(--line); }
.finger-table span, .finger-table strong { padding: 8px 11px; font-size: 10px; }
.finger-table strong { color: #6d5962; }
.finger-table span { color: #917b85; text-align: right; }
.finger-head { background: #fbf8f9; color: #ac98a0; }
.review-note { margin-top: 12px; padding: 10px; border-radius: 9px; color: #936a51; background: #fff5e9; font-size: 10px; }
.measurement-images { margin-top: 12px; display: flex; gap: 8px; }
.measurement-images .el-image { width: 52px; height: 52px; border-radius: 8px; }
.profile-card > footer { margin-top: 18px; padding-top: 15px; display: flex; align-items: center; border-top: 1px solid var(--line); }
.footer-spacer { flex: 1; }
.empty-state { padding: 70px 20px; border: 1px dashed #dec8d1; border-radius: 22px; background: rgba(255,255,255,.7); text-align: center; }
.empty-icon { width: 72px; height: 72px; margin: 0 auto 18px; display: grid; place-items: center; border-radius: 28px; color: #fff; background: linear-gradient(145deg, #e397b2, #a9456b); font: italic 25px Georgia, serif; }
.empty-state h2 { color: var(--brand-deep); font-size: 20px; }
.empty-state p { margin: 8px 0 20px; color: #9d8992; font-size: 12px; }
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
.measurement-heading { margin: 5px 0 13px; display: flex; align-items: center; justify-content: space-between; }
.measurement-heading strong { color: var(--brand-deep); font-size: 14px; }
.measurement-heading p { margin-top: 4px; color: #a08d95; font-size: 10px; }
.measurement-form { margin-bottom: 18px; overflow: hidden; border: 1px solid var(--line); border-radius: 13px; }
.measurement-form-head, .measurement-form-row { display: grid; grid-template-columns: 110px 1fr 1fr; align-items: center; gap: 12px; padding: 10px 14px; }
.measurement-form-head { color: #a08d95; background: #fbf8f9; font-size: 10px; }
.measurement-form-row + .measurement-form-row { border-top: 1px solid var(--line); }
.measurement-form-row strong { color: #6e5b64; font-size: 11px; }
.measurement-form-row .el-input-number { width: 100%; }
.tutorial-intro { margin-bottom: 18px; text-align: center; }
.tutorial-intro strong { color: var(--brand-deep); font-size: 17px; }
.tutorial-intro p { margin-top: 5px; color: #96828b; font-size: 11px; }
.tutorial-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
.tutorial-grid > div { position: relative; padding: 16px; border-radius: 15px; background: #fbf5f7; text-align: center; }
.tutorial-grid i { position: absolute; top: 9px; left: 10px; color: #c88aa1; font: 10px Georgia, serif; }
.tutorial-grid strong, .tutorial-grid p { display: block; }
.tutorial-grid strong { margin-top: 10px; color: var(--brand-deep); font-size: 12px; }
.tutorial-grid p { margin-top: 5px; color: #9e8992; font-size: 9px; line-height: 1.5; }
.tutorial-nail { position: relative; width: 54px; height: 88px; margin: 8px auto 0; display: block; border-radius: 28px 28px 18px 18px; background: linear-gradient(#f4b7b0, #e29b94); box-shadow: inset 0 0 0 8px #efd2c6; }
.tutorial-nail.tape::after, .tutorial-nail.curve::after, .tutorial-nail.read::after { content: ""; position: absolute; top: 45px; left: -8px; width: 70px; height: 14px; border: 1px solid #8c6c74; border-radius: 5px; background: repeating-linear-gradient(90deg, #fff 0 6px, #8c6c74 7px, #fff 8px); transform: rotate(-3deg); }
.tutorial-nail.curve::after { border-radius: 50%; transform: perspective(50px) rotateX(18deg); }
.tutorial-nail.read::after { transform: rotate(4deg); }
.tutorial-tip { margin-top: 16px; padding: 12px; border-radius: 10px; color: #816d76; background: #fff7e9; font-size: 10px; text-align: center; }
@media (max-width: 760px) {
  .profiles-page { padding: 36px 14px 50px; }
  .page-heading { align-items: flex-start; flex-direction: column; }
  .profile-grid { grid-template-columns: 1fr; }
  .measurement-notice { align-items: flex-start; }
  .measurement-notice button { display: none; }
  .tutorial-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 520px) {
  .form-grid { grid-template-columns: 1fr; gap: 0; }
  .measurement-form-head, .measurement-form-row { grid-template-columns: 68px 1fr 1fr; gap: 6px; padding-inline: 8px; }
  .tutorial-grid { grid-template-columns: 1fr; }
}
</style>
