<template>
  <div class="auth-page">
    <div class="auth-shell" :class="{ 'admin-variant': admin }">
      <section class="auth-visual">
        <div class="visual-brand"><span class="visual-logo">Y</span><strong>优优我思</strong></div>
        <div class="visual-copy">
          <span>{{ eyebrow }}</span>
          <h1>{{ title }}</h1>
          <p>{{ description }}</p>
        </div>
        <div class="visual-art" aria-hidden="true">
          <i class="shape shape-one"></i><i class="shape shape-two"></i><i class="shape shape-three"></i>
          <b>{{ admin ? 'ADMIN' : 'BEAUTY' }}</b>
        </div>
        <div class="visual-foot">{{ admin ? 'SECURE MANAGEMENT PORTAL' : 'DESIGNED FOR EVERY MOOD' }}</div>
      </section>
      <section class="auth-panel"><slot /></section>
    </div>
  </div>
</template>

<script setup>
defineProps({
  eyebrow: { type: String, default: 'WELCOME TO YOUYOU' },
  title: { type: String, required: true },
  description: { type: String, required: true },
  admin: { type: Boolean, default: false }
})
</script>

<style scoped>
.auth-page { max-width: 1080px; min-height: 650px; margin: 0 auto; padding: 48px 24px 60px; display: flex; align-items: center; justify-content: center; }
.auth-shell { width: 100%; min-height: 560px; display: grid; grid-template-columns: .95fr 1.05fr; overflow: hidden; border: 1px solid var(--line); border-radius: 30px; background: #fff; box-shadow: var(--shadow-md); }
.auth-visual { position: relative; min-height: 560px; padding: 42px; display: flex; flex-direction: column; overflow: hidden; color: #fff; background: linear-gradient(145deg, #b94c75, #6b3048 72%, #432431); }
.visual-brand { position: relative; z-index: 2; display: flex; align-items: center; gap: 11px; letter-spacing: .12em; }
.visual-logo { width: 38px; height: 38px; display: flex; align-items: center; justify-content: center; border-radius: 13px 13px 18px 18px; color: #833851; background: #fff0f5; font-family: Georgia, serif; font-size: 20px; font-style: italic; transform: rotate(-4deg); }
.visual-copy { position: relative; z-index: 2; max-width: 390px; margin: auto 0; }
.visual-copy > span { color: #f3b9cd; font-size: 9px; font-weight: 800; letter-spacing: .23em; }
.visual-copy h1 { margin: 13px 0 18px; font-family: Georgia, "Songti SC", serif; font-size: 45px; font-weight: 500; line-height: 1.2; white-space: pre-line; }
.visual-copy p { color: #e1c4cf; font-size: 13px; line-height: 1.9; }
.visual-art { position: absolute; right: -80px; bottom: -110px; width: 330px; height: 330px; border: 1px solid rgba(255,255,255,.13); border-radius: 50%; box-shadow: 0 0 0 50px rgba(255,255,255,.035); }
.visual-art b { position: absolute; top: 95px; left: 84px; color: rgba(255,255,255,.11); font-family: Georgia, serif; font-size: 44px; letter-spacing: .12em; transform: rotate(-18deg); }
.shape { position: absolute; z-index: 2; width: 45px; height: 112px; border: 5px solid rgba(255,255,255,.28); border-radius: 28px 28px 20px 20px; }
.shape-one { top: 16px; left: 90px; background: linear-gradient(#efb5c8, #c45c82); transform: rotate(-24deg); }
.shape-two { top: 50px; left: 155px; background: linear-gradient(#8f3f5c, #e18eaa); transform: rotate(10deg); }
.shape-three { top: 114px; left: 210px; background: linear-gradient(#f9dce6, #b84d74); transform: rotate(36deg) scale(.88); }
.visual-foot { position: relative; z-index: 2; color: #a9798c; font-size: 8px; letter-spacing: .22em; }
.auth-panel { padding: 48px 58px; display: flex; flex-direction: column; justify-content: center; background: #fff; }
.admin-variant .auth-visual { background: linear-gradient(145deg, #3c334e, #242333 70%, #1b1c29); }
.admin-variant .visual-logo { color: #4c4666; background: #f0edff; }
.admin-variant .visual-copy > span { color: #c6bbf2; }
.admin-variant .shape-one { background: linear-gradient(#b7aaed, #7562c5); }
.admin-variant .shape-two { background: linear-gradient(#4f467d, #a594e4); }
.admin-variant .shape-three { background: linear-gradient(#e0daf9, #6e60aa); }
.auth-panel :deep(.auth-form-heading > span) { color: var(--brand-primary); font-size: 9px; font-weight: 800; letter-spacing: .2em; }
.auth-panel :deep(.auth-form-heading h2) { margin: 8px 0 7px; color: var(--brand-deep); font-family: Georgia, "Songti SC", serif; font-size: 31px; font-weight: 500; }
.auth-panel :deep(.auth-form-heading p) { color: #a18e96; font-size: 11px; }
.auth-panel :deep(.auth-form) { margin-top: 28px; }
.auth-panel :deep(.el-form-item__label) { color: #6d5a63; font-size: 11px; font-weight: 700; }
.auth-panel :deep(.el-input__wrapper) { min-height: 44px; border: 1px solid var(--line); border-radius: 12px; background: #fcfafb; box-shadow: none; }
.auth-panel :deep(.el-input__wrapper.is-focus) { border-color: #d889a5; box-shadow: 0 0 0 3px rgba(201,79,124,.08); }
.auth-panel :deep(.submit-button) { width: 100%; min-height: 46px; margin-top: 5px; }
.auth-panel :deep(.auth-footer) { margin-top: 18px; color: #9e8b94; text-align: center; font-size: 11px; }
.auth-panel :deep(.auth-footer a) { margin-left: 6px; font-weight: 700; }
.auth-panel :deep(.form-grid) { display: grid; grid-template-columns: 1fr 1fr; gap: 0 14px; }

@media (max-width: 800px) {
  .auth-page { padding: 34px 14px; }
  .auth-shell { max-width: 560px; grid-template-columns: 1fr; }
  .auth-visual { min-height: 260px; padding: 30px; }
  .visual-copy { margin: 42px 0 25px; }
  .visual-copy h1 { font-size: 34px; }
  .visual-art { opacity: .65; transform: scale(.7); transform-origin: right bottom; }
  .auth-panel { padding: 38px 32px; }
}

@media (max-width: 500px) {
  .auth-panel { padding: 32px 22px; }
  .auth-panel :deep(.form-grid) { grid-template-columns: 1fr; gap: 0; }
}
</style>
