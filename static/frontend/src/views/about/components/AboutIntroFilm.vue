<template>
  <!--
    自我介绍影片（代码驱动的动态图形短片，内容由后台影片配置驱动）
    Code-driven self-intro film: 20 scenes / ~96s, rAF clock + canvas dust FX + CSS choreography.
    节奏原则：同一时刻只聚焦一个主题，信息逐条揭示；项目经历前移；亮点区先总览，再逐项「标题帧 → 详情」。
    自动播放（滚出视口/切后台自动暂停，回来续播）；配乐复用 promo-music.mp3（循环），点击播放器控件后出声。
  -->
  <div
    ref="rootRef"
    class="aif"
    tabindex="0"
    role="region"
    :aria-label="identity.ariaLabel || '自我介绍影片'"
    :class="{ 'is-paused': started && !playing && !ended && !reduced, 'is-static': reduced, 'is-ended': ended, 'ctrl-hide': ctrlHide }"
    @keydown="onKey"
    @mouseenter="ctrlWake"
    @mousemove="ctrlWake"
    @mouseleave="ctrlLease"
    @pointerdown.passive="ctrlWake"
  >
    <audio ref="audioRef" :src="promoMusic" preload="auto" loop @loadedmetadata="onAudioMeta" @play="onAudioPlay"></audio>

    <!-- 1280×720 舞台，等比缩放适配容器 -->
    <div ref="stageRef" class="aif-stage">
      <i ref="cutRef" class="aif-cut" aria-hidden="true"></i>
      <div class="aif-bg" aria-hidden="true">
        <i class="aif-glow g1"></i>
        <i class="aif-glow g2"></i>
        <i class="aif-glow g3"></i>
        <i class="aif-grid"></i>
      </div>
      <canvas ref="canvasRef" class="aif-canvas" aria-hidden="true"></canvas>

      <!-- ══════════ S1 · 开场 ══════════ -->
      <section class="aif-scene s-open">
        <i class="guide-line" aria-hidden="true"></i>
        <div class="so-top">
          <span class="aif-kicker">Self Introduction</span>
          <span class="so-range">{{ identity.period }}</span>
        </div>
        <div class="so-mid">
          <h2 class="so-name"><span>{{ identity.nameEn }}</span></h2>
          <p class="so-cn">{{ identity.name }} <i>·</i> {{ identity.role }}</p>
          <i class="so-rule"></i>
          <p class="so-l1">{{ identity.tenure }}</p>
          <p class="so-l2">{{ identity.tagline }}</p>
        </div>
        <div class="so-foot">
          <template v-for="(tag, ti) in identity.footTags || []" :key="ti">
            <span>{{ tag }}</span><i v-if="ti < identity.footTags.length - 1"></i>
          </template>
        </div>
      </section>

      <!-- ══════════ S2 · 技术背景（四张能力卡逐张点亮） ══════════ -->
      <section class="aif-scene s-stack">
        <header class="aif-head">
          <p class="aif-kicker">{{ stackData.kicker }}</p>
          <h2 class="aif-hl">{{ stackData.headline }}</h2>
        </header>
        <div class="st-grid">
          <div
            v-for="(lane, i) in lanes"
            :key="lane.title"
            class="st-card"
            :style="{ '--i': i, '--c': lane.color }"
          >
            <div class="st-top">
              <span class="st-no">0{{ i + 1 }}</span>
              <h3>{{ lane.title }}</h3>
            </div>
            <p v-for="line in lane.lines" :key="line">{{ line }}</p>
          </div>
        </div>
        <p class="st-foot">{{ stackData.foot }}</p>
      </section>

      <!-- ══════════ S3 · 项目总览（单项目详解前的全貌） ══════════ -->
      <section class="aif-scene s-overview">
        <header class="aif-head">
          <p class="aif-kicker">{{ overviewData.kicker }}</p>
          <h2 class="aif-hl">{{ overviewData.headline }}</h2>
          <p class="ov-lead">{{ overviewData.lead }}</p>
        </header>
        <div class="ov-grid">
          <div
            v-for="(o, i) in projectOverview"
            :key="o.name"
            class="ov-tile"
            :style="{ '--i': i, '--c': o.color }"
          >
            <div class="ov-top">
              <span class="ov-no">{{ o.no }}</span>
              <em v-if="o.now" class="ov-now">{{ overviewData.nowLabel }}</em>
            </div>
            <h3 class="ov-name">{{ o.name }}</h3>
            <p class="ov-tag">{{ o.tag }}</p>
          </div>
        </div>
      </section>

      <!-- ══════════ S4–S8 · 项目经历（每个项目独立场景：左要点 + 右示意图） ══════════ -->
      <section
        v-for="(p, pi) in projectScenes"
        :key="p.title"
        class="aif-scene s-proj"
        :class="{ 'is-p4': pi === 3 }"
        :style="{ '--pc': p.color }"
      >
        <div class="proj-grid">
          <div class="proj-left">
            <i class="pj-guide" aria-hidden="true"></i>
            <p class="aif-kicker">
              {{ projectKicker }} · 0{{ pi + 1 }} / 0{{ projectScenes.length }}
              <em v-if="p.now" class="pj-now">{{ projectNowLabel }}</em>
            </p>
            <h2 class="pj-title">{{ p.title }}</h2>
            <p class="pj-tag">{{ p.tag }}</p>
            <div class="pj-beats">
              <div v-for="(b, i) in p.beats" :key="b.num" class="pj-beat" :style="{ '--i': i }">
                <b>{{ b.num }}</b>
                <span>{{ b.text }}</span>
              </div>
            </div>
          </div>

          <aside class="proj-diagram">
            <!-- 04 Txing AI：真实界面三联窗（文案来自影片配置，截图走 COS 签名 URL） -->
            <template v-if="pi === 3">
              <p class="dg-title">{{ p.diagram?.title }}</p>
              <div class="p4-window">
                <div class="p4-bar">
                  <i></i><i></i><i></i>
                  <span class="p4-url">{{ p.diagram?.urls?.[p4ShotIndex] }}</span>
                  <span class="p4-tag">{{ p.diagram?.barTag }}</span>
                </div>
                <div class="p4-view">
                  <img
                    v-for="(shot, k) in p4Shots"
                    :key="shot.key || k"
                    class="p4-shot"
                    :class="[`s${k}`, { 'is-active': p4ShotIndex === k }]"
                    :src="shot.url"
                    alt=""
                    draggable="false"
                    decoding="async"
                  />
                  <span class="p4-caption">{{ p4Shots[p4ShotIndex]?.caption }}</span>
                </div>
              </div>
              <p class="p4-note">{{ p.diagram?.note }}</p>
            </template>

            <!-- 其余项目：通用图示（标题 + 竖向流程 blocks，相邻块自动穿插连接线） -->
            <template v-else>
              <p class="dg-title">{{ p.diagram?.title }}</p>
              <template v-for="(blk, bi) in p.diagram?.blocks || []" :key="bi">
                <i v-if="bi > 0 && blk.type !== 'kb'" class="dg-conn"></i>
                <div v-if="blk.type === 'row'" class="dg-row" :data-beat="blk.beat">
                  <span v-for="(item, ii) in blk.items || []" :key="ii" class="dg-box dg-down">{{ item.title }}</span>
                </div>
                <div v-else-if="blk.type === 'kb'" class="dg-kb" :data-beat="blk.beat">
                  <b>{{ blk.title }}</b>
                  <span>{{ blk.sub }}</span>
                </div>
                <div
                  v-else
                  class="dg-box"
                  :class="{ 'dg-accent': blk.accent, 'dg-slim': blk.slim }"
                  :data-beat="blk.beat"
                >
                  <b>{{ blk.title }}</b>
                  <div
                    v-if="(blk.chips || []).length"
                    :class="blk.layout === 'grid3' ? 'dg-grid3' : blk.layout === 'grid2' ? 'dg-grid2' : 'dg-row'"
                  >
                    <span v-for="(chip, ci) in blk.chips" :key="ci" class="dg-chip">
                      <template v-if="typeof chip === 'string'">{{ chip }}</template>
                      <template v-else>{{ chip.main }}<br />{{ chip.sub }}</template>
                    </span>
                  </div>
                </div>
              </template>
            </template>
          </aside>
        </div>
        <i class="pj-wm" aria-hidden="true">0{{ pi + 1 }}</i>
      </section>

      <!-- ══════════ 核心亮点 · 总览帧「为什么选择我？」 ══════════ -->
      <section class="aif-scene s-highlights">
        <header class="aif-head">
          <p class="aif-kicker">{{ highlightsData.kicker }}</p>
          <h2 class="aif-hl">{{ highlightsData.title }}</h2>
        </header>
        <div class="hl-list">
          <div
            v-for="(h, i) in highlights"
            :key="h.id"
            class="hl-item"
            :style="{ '--i': i, '--c': h.color }"
          >
            <span class="hl-no">{{ h.no }}</span>
            <h3>{{ h.title }}</h3>
            <p>{{ h.tag }}</p>
          </div>
        </div>
      </section>

      <!-- ══════════ 核心亮点 · 逐项：先单独一帧印出标题，再切入详情 ══════════ -->
      <template v-for="h in highlights" :key="h.id">
        <section class="aif-scene s-hl-title" :style="{ '--pc': h.color }">
          <i class="ht-guide" aria-hidden="true"></i>
          <div class="ht-inner">
            <p class="aif-kicker">{{ highlightsData.titleKicker }} · {{ h.no }} / 0{{ highlights.length }}</p>
            <h2 class="ht-title"><span>{{ h.title }}</span></h2>
            <p class="ht-tag">{{ h.tag }}</p>
          </div>
          <i class="ht-num" aria-hidden="true">{{ h.no }}</i>
        </section>

        <section v-if="h.id === 'fullstack'" class="aif-scene s-fullstack">
          <header class="aif-head">
            <p class="aif-kicker">{{ fullStackDetail.kicker }}</p>
            <h2 class="aif-hl">{{ fullStackDetail.headline }}</h2>
          </header>
          <div class="fs-grid">
            <div
              v-for="(d, i) in fullStackDims"
              :key="d.name"
              class="fs-card"
              :style="{ '--i': i, '--c': d.color }"
            >
              <div class="fs-top">
                <span class="fs-no">0{{ i + 1 }}</span>
                <h3>{{ d.name }}</h3>
              </div>
              <p class="fs-line">{{ d.line1 }}</p>
              <p class="fs-line">{{ d.line2 }}</p>
            </div>
          </div>
          <p class="fs-foot">{{ fullStackDetail.foot }}</p>
        </section>

        <section v-else-if="h.id === 'debug'" class="aif-scene s-debug">
        <header class="aif-head">
          <p class="aif-kicker">{{ debugDetail.kicker }}</p>
          <h2 class="aif-hl">{{ debugDetail.headline }}</h2>
        </header>
        <div class="db-stage">
          <div v-for="(c, i) in debugCases" :key="c.issue" class="db-case">
            <p class="db-step">案例 0{{ i + 1 }} <span>/ 0{{ debugCases.length }}</span></p>
            <h3 class="db-issue"><i></i>{{ c.issue }}</h3>
            <div class="db-row r1">
              <span class="db-label lb-cause">根因</span>
              <p>{{ c.cause }}</p>
            </div>
            <div class="db-row r2">
              <span class="db-label lb-fix">修复</span>
              <p>{{ c.fix }}</p>
            </div>
          </div>
        </div>
        <div class="db-foot">
          <p>{{ debugDetail.foot }}</p>
          <span class="db-dots" aria-hidden="true"><i v-for="(c, i) in debugCases" :key="i"></i></span>
        </div>
        </section>

        <section v-else-if="h.id === 'zero'" class="aif-scene s-zero">
        <header class="aif-head">
          <p class="aif-kicker">{{ zeroDetail.kicker }}</p>
          <h2 class="aif-hl">{{ zeroDetail.headline }}</h2>
        </header>
        <div class="zr-list">
          <div v-for="(z, i) in speedRows" :key="z.name" class="zr-row" :style="{ '--i': i }">
            <b>{{ z.dur }}</b>
            <span>{{ z.name }}</span>
          </div>
        </div>
        <p class="zr-sum-line"><b>{{ zeroDetail.sumValue }}</b> {{ zeroDetail.sumText }}</p>
        </section>

        <section v-else-if="h.id === 'abstract'" class="aif-scene s-abstract">
        <header class="aif-head">
          <p class="aif-kicker">{{ abstractDetail.kicker }}</p>
          <h2 class="aif-hl">{{ abstractDetail.headline }}</h2>
        </header>
        <div class="ab-flow">
          <div class="ab-in">
            <span v-for="(c, i) in abstractInputs" :key="c" class="ab-chip" :style="{ '--i': i }">
              <i></i>{{ c }}
            </span>
          </div>
          <div class="ab-mid">
            <i class="ab-line ab-line-l"></i>
            <div class="ab-core">
              <b>{{ abstractDetail.coreTitle }}</b>
              <i>{{ abstractDetail.coreSub }}</i>
            </div>
            <i class="ab-line ab-line-r"></i>
          </div>
          <div class="ab-out">
            <div v-for="(o, i) in abstractOutputs" :key="o.label" class="ab-item" :style="{ '--i': i }">
              <span>{{ o.label }}</span>
              <em>{{ o.badge }}</em>
            </div>
          </div>
        </div>
        <div class="ab-stats">
          <div v-for="(s, i) in abstractStats" :key="s.label" class="ab-stat" :style="{ '--i': i }">
            <b>{{ s.value }}</b>
            <span>{{ s.label }}</span>
          </div>
        </div>
        </section>

        <section v-else class="aif-scene s-why">
        <header class="aif-head">
          <p class="aif-kicker">{{ whyDetail.kicker }}</p>
          <h2 class="aif-hl">{{ whyDetail.headline }}</h2>
        </header>
        <div class="wy-list">
          <div v-for="(w, i) in whyRows" :key="w.key" class="wy-row" :style="{ '--i': i }">
            <b>{{ w.key }}</b>
            <span>{{ w.desc }}</span>
          </div>
        </div>
        </section>
      </template>

      <!-- ══════════ S12 · 尾板 ══════════ -->
      <section class="aif-scene s-end">
        <div class="se-wrap">
          <p class="aif-kicker se-k">Self Introduction · {{ identity.period }}</p>
          <h2 class="se-name"><span>{{ identity.nameEn }}</span></h2>
          <p class="se-cn">{{ identity.name }} · {{ identity.role }}</p>
          <p class="se-line">{{ identity.endLine }}</p>
          <p class="se-next">{{ identity.endNext }}</p>
          <p class="se-next se-next2">{{ endNext2 }}</p>
        </div>
        <span class="se-foot">{{ identity.github }}</span>
      </section>

      <i class="aif-grain" aria-hidden="true"></i>
      <i class="aif-vignette" aria-hidden="true"></i>
    </div>

    <!-- 播放控制条 -->
    <div class="aif-ctrl" @click.stop @mouseenter="ctrlHold" @mouseleave="ctrlRelease">
      <button class="aif-btn" :aria-label="playing ? '暂停' : '播放'" @click="togglePlay">
        <svg v-if="!playing || ended" viewBox="0 0 24 24" width="18" height="18"><path fill="currentColor" d="M8 5.14v14l11-7l-11-7Z"/></svg>
        <svg v-else viewBox="0 0 24 24" width="18" height="18"><path fill="currentColor" d="M6 5h4v14H6V5Zm8 0h4v14h-4V5Z"/></svg>
      </button>
      <div
        class="aif-track"
        ref="trackRef"
        role="slider"
        tabindex="0"
        aria-label="播放进度"
        aria-valuemin="0"
        aria-valuemax="100"
        @pointerdown="onTrackDown"
        @pointermove="onTrackMove"
        @pointerup="onTrackUp"
        @pointercancel="onTrackUp"
      >
        <i class="aif-track-fill" ref="trackFillRef"></i>
        <span class="aif-track-tip" ref="trackTipRef">00:00</span>
      </div>
      <span class="aif-scene-name" ref="sceneNameRef">开场</span>
      <span class="aif-time"><b ref="timeCurRef">00:00</b>&nbsp;/&nbsp;{{ fmtTime(TOTAL_CEIL) }}</span>
      <button class="aif-btn" aria-label="重播" @click="replay">
        <svg viewBox="0 0 24 24" width="17" height="17"><path fill="currentColor" d="M12 5V1L7 6l5 5V7a6 6 0 1 0 6 6H4a8 8 0 1 0 8-8Z"/></svg>
      </button>
      <button class="aif-btn" :aria-label="audioOn && audioLive ? '关闭音效' : '开启音效'" @click="toggleAudio">
        <svg v-if="audioOn && audioLive" viewBox="0 0 24 24" width="17" height="17"><path fill="currentColor" d="M3 9v6h4l5 5V4L7 9H3zm13.5 3c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z"/></svg>
        <svg v-else viewBox="0 0 24 24" width="17" height="17"><path fill="currentColor" d="M16.5 12c0-1.77-1.02-3.29-2.5-4.03v2.21l2.45 2.45c.03-.2.05-.41.05-.63zm2.5 0c0 .94-.2 1.82-.54 2.64l1.51 1.51C20.63 14.91 21 13.5 21 12c0-4.28-2.99-7.86-7-8.77v2.06c2.89.86 5 3.54 5 6.71zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06c1.38-.31 2.63-.95 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z"/></svg>
      </button>
      <button class="aif-btn" :aria-label="isFs ? '退出全屏' : '全屏'" @click="toggleFs">
        <svg v-if="!isFs" viewBox="0 0 24 24" width="17" height="17"><path fill="currentColor" d="M4 4h6v2H6v4H4V4Zm10 0h6v6h-2V6h-4V4ZM4 14h2v4h4v2H4v-6Zm14 0h2v6h-6v-2h4v-4Z"/></svg>
        <svg v-else viewBox="0 0 24 24" width="17" height="17"><path fill="currentColor" d="M9 4h2v6H5V8h4V4Zm4 0h2v4h4v2h-6V4ZM5 14h6v6H9v-4H5v-2Zm10 0h4v2h-4v4h-2v-6Z"/></svg>
      </button>
    </div>

    <transition name="aif-fade">
      <button v-if="ended" type="button" class="aif-replay-chip" @click="replay">
        <svg viewBox="0 0 24 24" width="18" height="18"><path fill="currentColor" d="M12 5V1L7 6l5 5V7a6 6 0 1 1-6 6H4a8 8 0 1 0 8-8Z"/></svg>
        重新播放
      </button>
    </transition>
  </div>
</template>

<script setup name="AboutIntroFilm">
import { ref, onMounted, onBeforeUnmount } from 'vue'
import promoMusic from '@/assets/promo-music.mp3' // 配乐（Mixkit Stock Music Free License，55s，循环播放）

const props = defineProps({
  film: { type: Object, required: true },
  projectsCount: { type: Number, default: 0 }
})

// 影片内容全部来自后台「自我介绍影片」配置（about_me_film.content）
// All film copy comes from the admin-managed about_me_film record
const filmContent = props.film?.content || {}
const identity = filmContent.identity || {}
const stackData = filmContent.stack || {}
const overviewData = filmContent.overview || {}
const projectsData = filmContent.projects || {}
const highlightsData = filmContent.highlights || {}
const details = highlightsData.details || {}
const fullStackDetail = details.fullstack || {}
const debugDetail = details.debug || {}
const zeroDetail = details.zero || {}
const abstractDetail = details.abstract || {}
const whyDetail = details.why || {}

const lanes = stackData.lanes || []
const projectOverview = overviewData.items || []
const projectScenes = projectsData.items || []
const projectKicker = projectsData.kicker || ''
const projectNowLabel = projectsData.nowLabel || ''
const p4Shots = (props.film?.shots || []).filter((sh) => sh?.url)
const p4ShotIndex = ref(0)
const fullStackDims = fullStackDetail.dims || []
const debugCases = debugDetail.cases || []
const speedRows = zeroDetail.rows || []
const abstractInputs = abstractDetail.inputs || []
const abstractOutputs = abstractDetail.outputs || []
const abstractStats = abstractDetail.stats || []
const whyRows = whyDetail.rows || []
const highlights = highlightsData.items || []

const endNext2 = (identity.endNext2 || '').replace('{projects}', String(props.projectsCount || 0))

// ───────── 影片脚本（场景顺序与模板 DOM 顺序严格一致） ─────────
const scenes = [
  { id: 'open', name: identity.sceneName || '开场', dur: 4.2 },
  { id: 'stack', name: stackData.sceneName || '技术背景', dur: 5.0 },
  { id: 'overview', name: overviewData.sceneName || '项目总览', dur: 4.8 },
  ...projectScenes.map((p, i) => ({
    id: `p${i + 1}`,
    name: p.title || `项目 ${i + 1}`,
    dur: p.dur || (i === 3 ? 8.2 : 6.8)
  })),
  { id: 'hi', name: highlightsData.title || '核心亮点', dur: highlightsData.dur || 3.8 },
  ...highlights.flatMap((h) => [
    { id: `${h.id}-title`, name: h.title || '亮点', dur: h.durTitle || 1.6 },
    { id: h.id, name: `${h.title || '亮点'} · 详解`, dur: h.durDetail || 5 }
  ]),
  { id: 'end', name: identity.endSceneName || '结尾', dur: 4.4 }
]
const TOTAL = scenes.reduce((s, x) => s + x.dur, 0)
const TOTAL_CEIL = Math.round(TOTAL)
const STARTS = []
scenes.reduce((acc, s) => { STARTS.push(acc); return acc + s.dur }, 0)
const DEBUG_IDX = scenes.findIndex((s) => s.id === 'debug')
const debugScene = scenes.find((s) => s.id === 'debug')
const DEBUG_STEP = (debugScene?.dur || 9.6) / Math.max(debugCases.length, 1)
const P1_IDX = scenes.findIndex((s) => s.id === 'p1')
const P4_IDX = scenes.findIndex((s) => s.id === 'p4')
const P5_IDX = scenes.findIndex((s) => s.id === 'p5')
// 章节切换时顶部光带扫过一次（片头/总览/项目/亮点总览/每个亮点标题/收尾）
const HI_IDX = scenes.findIndex((s) => s.id === 'hi')
const TITLE_IDXS = highlights.map((h) => scenes.findIndex((s) => s.id === `${h.id}-title`))
const CUT_AT = new Set([
  scenes.findIndex((s) => s.id === 'stack'),
  scenes.findIndex((s) => s.id === 'overview'),
  P1_IDX,
  HI_IDX,
  ...TITLE_IDXS,
  scenes.findIndex((s) => s.id === 'end')
])
const STAGE_W = 1280
const STAGE_H = 720

const rootRef = ref(null)
const stageRef = ref(null)
const cutRef = ref(null)
const canvasRef = ref(null)
const trackRef = ref(null)
const trackFillRef = ref(null)
const trackTipRef = ref(null)
const sceneNameRef = ref(null)
const timeCurRef = ref(null)
const audioRef = ref(null)

const started = ref(false)
const playing = ref(false)
const ended = ref(false)
const ctrlHide = ref(false)
const isFs = ref(false)
const reduced =
  typeof window !== 'undefined' && window.matchMedia
    ? window.matchMedia('(prefers-reduced-motion: reduce)').matches
    : false

let t = 0
let raf = 0
let lastTs = 0
let activeIdx = -1
let ctrlTimer = 0
let autoPaused = false
let destroyed = false
let sceneEls = []
let trackEl = null
let debugCaseEls = []
let debugDotEls = []
let lastDebugK = -1
// 项目场景：要点 ↔ 示意图联动缓存（按 scene 索引）
let projFx = new Map()

const fmtTime = (s) => {
  const m = Math.floor(s / 60)
  const ss = Math.floor(s % 60)
  return `${String(m).padStart(2, '0')}:${String(ss).padStart(2, '0')}`
}
const idxAt = (time) => {
  for (let i = scenes.length - 1; i >= 0; i--) if (time >= STARTS[i]) return i
  return 0
}

// 进入场景：切换 .is-on（强制回流让 CSS 动画重放，seek 也走这里）
const resetDebugFx = () => {
  debugCaseEls.forEach((el) => el.classList.remove('is-active'))
  debugDotEls.forEach((el) => el.classList.remove('is-on'))
  lastDebugK = -1
}
const resetProjFx = (sceneIdx) => {
  const fx = projFx.get(sceneIdx)
  if (!fx) return
  fx.beats.forEach((el) => el.classList.remove('is-active'))
  fx.hots.forEach((el) => el.classList.remove('is-hot'))
  fx.lastK = -2
}
const runCut = () => {
  const cut = cutRef.value
  if (!cut) return
  cut.classList.remove('is-run')
  void cut.offsetWidth
  cut.classList.add('is-run')
}
const activate = (idx, force = false) => {
  if (idx === activeIdx && !force) return
  const dir = activeIdx < 0 || idx >= activeIdx ? 1 : -1
  if (activeIdx === DEBUG_IDX && idx !== DEBUG_IDX) resetDebugFx()
  if (projFx.has(activeIdx)) resetProjFx(activeIdx)
  if (activeIdx >= 0 && sceneEls[activeIdx]) sceneEls[activeIdx].classList.remove('is-on')
  activeIdx = idx
  const el = sceneEls[idx]
  if (!el) return
  el.style.setProperty('--in-x', `${dir >= 0 ? 28 : -28}px`)
  void el.offsetWidth
  el.classList.add('is-on')
  if (CUT_AT.has(idx)) runCut()
  if (sceneNameRef.value) sceneNameRef.value.textContent = scenes[idx].name
  if (idx === DEBUG_IDX) lastDebugK = -1 // 回到排障场景时按当前时间重新定位案例
  if (idx === P4_IDX) p4ShotIndex.value = 0
}

// ───────── 画布：缓慢飘浮的光尘（确定性计算，seek 安全） ─────────
let ctx = null
let dust = []
const initDust = () => {
  dust = []
  for (let i = 0; i < 90; i++) {
    dust.push({
      x: Math.random() * STAGE_W,
      y: Math.random() * STAGE_H,
      r: 0.6 + Math.random() * 1.7,
      spd: 0.4 + Math.random() * 1.3,
      rise: 0.25 + Math.random() * 0.8,
      ph: Math.random() * Math.PI * 2,
      tw: 0.35 + Math.random() * 1.0
    })
  }
}
const drawCanvas = () => {
  if (!ctx) return
  ctx.clearRect(0, 0, STAGE_W, STAGE_H)
  for (const d of dust) {
    const x = (((d.x - t * d.spd * 9) % STAGE_W) + STAGE_W) % STAGE_W
    const y = (((d.y - t * d.rise * 7 + Math.sin(t * 0.22 + d.ph) * 14) % STAGE_H) + STAGE_H) % STAGE_H
    const a = 0.12 + 0.28 * (0.5 + 0.5 * Math.sin(t * d.tw + d.ph))
    ctx.beginPath()
    ctx.fillStyle = `rgba(182,210,255,${a.toFixed(3)})`
    ctx.arc(x, y, d.r, 0, Math.PI * 2)
    ctx.fill()
  }
}

// 场景内驱动：排障场景「单案例聚焦」随时间切换，其余均为纯 CSS 逐条动画
const runSceneFx = (idx, local) => {
  // 项目场景：要点逐条出现时，对应示意图模块同步点亮（文字 ↔ 图 视线联动）
  if (projFx.has(idx)) {
    const fx = projFx.get(idx)
    const k = local < 0.8 ? -1 : local < 1.75 ? 0 : local < 2.7 ? 1 : 2
    if (k !== fx.lastK) {
      fx.lastK = k
      fx.beats.forEach((el, i) => el.classList.toggle('is-active', i === k))
      fx.hots.forEach((el) => el.classList.toggle('is-hot', Number(el.dataset.beat) === k))
    }
    // Txing AI：真实界面三联窗随要点切换（0.8s / 1.75s 两条要点对应后两张图）
    if (idx === P4_IDX && p4Shots.length) {
      const shot = Math.min(p4Shots.length - 1, local < 1.45 ? 0 : local < 2.45 ? 1 : 2)
      if (shot !== p4ShotIndex.value) p4ShotIndex.value = shot
    }
    return
  }
  if (idx !== DEBUG_IDX || !debugCaseEls.length) return
  const k = Math.min(debugCaseEls.length - 1, Math.max(0, Math.floor(local / DEBUG_STEP)))
  if (k === lastDebugK) return
  lastDebugK = k
  debugCaseEls.forEach((el, i) => el.classList.toggle('is-active', i === k))
  debugDotEls.forEach((el, i) => el.classList.toggle('is-on', i === k))
}

const tick = (ts) => {
  if (destroyed) return
  raf = requestAnimationFrame(tick)
  if (!playing.value) { lastTs = ts; return }
  let dt = (ts - lastTs) / 1000
  lastTs = ts
  if (dt < 0) dt = 0 // rAF 时间戳可能略早于挂载时的 performance.now()
  if (dt > 0.06) dt = 0.06
  t += dt
  if (t >= TOTAL) { t = TOTAL - 0.001; finish() }
  render()
}

let driftFrame = 0
const render = () => {
  const idx = idxAt(t)
  activate(idx)
  runSceneFx(idx, t - STARTS[idx])
  drawCanvas()
  // 音画漂移校正：每 ~45 帧检查一次（低帧率 / loop 接缝时对齐配乐）
  if (playing.value && audioLive.value && audioOn.value && audioRef.value && audioRef.value.readyState >= 1) {
    if (++driftFrame % 45 === 0) {
      const a = audioRef.value
      const expect = audioTarget()
      if (!a.paused && Math.abs(a.currentTime - expect) > 0.4) {
        try { a.currentTime = expect } catch { /* noop */ }
      }
    }
  }
  if (trackFillRef.value) trackFillRef.value.style.width = ((t / TOTAL) * 100).toFixed(2) + '%'
  if (timeCurRef.value) {
    const txt = fmtTime(t)
    if (timeCurRef.value.textContent !== txt) timeCurRef.value.textContent = txt
  }
}

const finish = () => {
  playing.value = false
  ended.value = true
  ctrlHide.value = false
  audioDuck()
}
const play = () => {
  if (ended.value || t >= TOTAL - 0.06) { replay(); return }
  started.value = true
  playing.value = true
  audioUnduck()
  ctrlLease()
}
const pause = () => {
  playing.value = false
  ctrlHide.value = false
  audioDuck()
}
const togglePlay = () => (playing.value ? pause() : play())
const replay = () => {
  ended.value = false
  t = 0
  activate(0, true)
  started.value = true
  playing.value = true
  syncAudio()
  audioUnduck()
  ctrlLease()
  render()
}
const seek = (time) => {
  t = Math.min(Math.max(time, 0), TOTAL - 0.001)
  ended.value = false
  activate(idxAt(t))
  render()
  syncAudio()
  if (playing.value) audioUnduck()
}

// 进度条拖动 seek
const trackFrac = (e) => {
  if (!trackEl) return 0
  const r = trackEl.getBoundingClientRect()
  return Math.min(Math.max((e.clientX - r.left) / r.width, 0), 1)
}
let scrubbing = false
let scrubWasPlaying = false
const onTrackDown = (e) => {
  scrubbing = true
  scrubWasPlaying = playing.value
  if (playing.value) pause()
  ctrlLease()
  trackEl?.setPointerCapture?.(e.pointerId)
  seek(trackFrac(e) * TOTAL)
}
const onTrackMove = (e) => {
  if (!trackEl) return
  const f = trackFrac(e)
  if (trackTipRef.value) {
    const w = trackEl.getBoundingClientRect().width
    trackTipRef.value.style.left = Math.min(Math.max(f * w, 26), Math.max(w - 26, 26)) + 'px'
    trackTipRef.value.textContent = fmtTime(f * TOTAL)
  }
  if (scrubbing) seek(f * TOTAL)
}
const onTrackUp = () => {
  if (!scrubbing) return
  scrubbing = false
  if (scrubWasPlaying && !ended.value) play()
}

const onKey = (e) => {
  // 焦点在播放器按钮上时交给按钮自身处理，避免空格被双重截获
  if (e.target && e.target.closest && e.target.closest('button')) return
  if (e.key === ' ' || e.key === 'k') { e.preventDefault(); ctrlWake(); togglePlay() }
  else if (e.key === 'ArrowRight') { e.preventDefault(); ctrlWake(); seek(t + 5) }
  else if (e.key === 'ArrowLeft') { e.preventDefault(); ctrlWake(); seek(t - 5) }
  else if (e.key === 'f') { ctrlWake(); toggleFs() }
  else if (e.key === 'Home') { e.preventDefault(); ctrlWake(); seek(0) }
}

const toggleFs = () => {
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {})
  else rootRef.value?.requestFullscreen?.()?.catch(() => {})
}
const onFsChange = () => {
  isFs.value = document.fullscreenElement === rootRef.value
  requestAnimationFrame(applyScale)
}

// 控制条自动隐藏（鼠标悬停在控制条上时不隐藏）
let ctrlHover = false
const ctrlWake = () => {
  ctrlHide.value = false
  clearTimeout(ctrlTimer)
  if (playing.value && !ctrlHover) ctrlTimer = setTimeout(() => { ctrlHide.value = true }, 2600)
}
const ctrlHold = () => { ctrlHover = true; ctrlWake() }
const ctrlRelease = () => { ctrlHover = false; ctrlWake() }
const ctrlLease = () => ctrlWake()

// ───────── 配乐（循环）：与影片时钟同步；无手势被拦截时静音，首次交互后出声 ─────────
const audioOn = ref(true)
const audioLive = ref(false)
let audioPendingSeek = null
// 影片时钟映射到循环配乐的时间点
const audioTarget = () => {
  const a = audioRef.value
  const d = a && a.duration
  return d && isFinite(d) ? t % d : t
}
const audioApplySeek = () => {
  const a = audioRef.value
  if (!a || audioPendingSeek == null) return
  try { a.currentTime = Math.min(audioPendingSeek, (a.duration || 55) - 0.05) } catch { /* noop */ }
  audioPendingSeek = null
}
const onAudioMeta = () => audioApplySeek()
const onAudioPlay = () => { audioLive.value = true }
const audioPlay = () => {
  const a = audioRef.value
  if (!a || !audioOn.value) return
  audioApplySeek()
  if (a.readyState >= 1 && Math.abs(a.currentTime - audioTarget()) > 0.3) {
    try { a.currentTime = audioTarget() } catch { /* noop */ }
  }
  if (!a.paused) return
  a.play().catch(() => {})
}
const audioDuck = () => { const a = audioRef.value; if (a && !a.paused) a.pause() }
const audioUnduck = () => { if (playing.value) audioPlay() }
const syncAudio = () => {
  const a = audioRef.value
  if (!a) return
  audioPendingSeek = audioTarget()
  if (a.readyState >= 1) audioApplySeek()
}
const toggleAudio = () => {
  if (!audioOn.value || !audioLive.value) {
    audioOn.value = true
    if (playing.value) audioPlay()
  } else {
    audioOn.value = false
    audioDuck()
  }
}

// ───────── 生命周期 ─────────
let ro = null
let io = null
const applyScale = () => {
  const root = rootRef.value
  const stage = stageRef.value
  if (!root || !stage) return
  const rw = root.clientWidth || STAGE_W
  const rh = root.clientHeight || (STAGE_W * 9) / 16
  const s = Math.min(rw / STAGE_W, rh / STAGE_H)
  const ox = (rw - STAGE_W * s) / 2
  const oy = (rh - STAGE_H * s) / 2
  stage.style.transform = `translate(${ox}px, ${oy}px) scale(${s})`
  const canvas = canvasRef.value
  if (canvas && ctx) {
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    canvas.width = Math.round(STAGE_W * s * dpr)
    canvas.height = Math.round(STAGE_H * s * dpr)
    ctx.setTransform(s * dpr, 0, 0, s * dpr, 0, 0)
    drawCanvas() // 暂停时 resize 也能保留光尘画面
  }
}
const autoPause = () => {
  if (!playing.value) return
  autoPaused = true
  pause()
}
const autoResume = () => {
  if (!autoPaused) return
  autoPaused = false
  play()
}
const onVis = () => (document.hidden ? autoPause() : autoResume())

onMounted(() => {
  sceneEls = Array.from(rootRef.value.querySelectorAll('.aif-scene'))
  trackEl = trackRef.value
  projFx = new Map()
  if (P1_IDX >= 0 && P5_IDX >= P1_IDX) {
    for (let i = P1_IDX; i <= P5_IDX; i++) {
      if (!sceneEls[i]) continue
      projFx.set(i, {
        beats: Array.from(sceneEls[i].querySelectorAll('.pj-beat')),
        hots: Array.from(sceneEls[i].querySelectorAll('[data-beat]')),
        lastK: -2
      })
    }
  }
  if (DEBUG_IDX >= 0) {
    debugCaseEls = Array.from(sceneEls[DEBUG_IDX].querySelectorAll('.db-case'))
    debugDotEls = Array.from(sceneEls[DEBUG_IDX].querySelectorAll('.db-dots i'))
  }
  ctx = canvasRef.value.getContext('2d')
  initDust()
  applyScale()
  ro = new ResizeObserver(applyScale)
  ro.observe(rootRef.value)
  io = new IntersectionObserver(
    (es) => es.forEach((e) => (e.isIntersecting ? autoResume() : autoPause())),
    { threshold: 0.2 }
  )
  io.observe(rootRef.value)
  document.addEventListener('visibilitychange', onVis)
  document.addEventListener('fullscreenchange', onFsChange)

  // 自动开播（招聘者进入页面即看到影片在放）；系统开启「减少动态效果」时保持静帧，点击播放才开始
  activate(0, true)
  render()
  lastTs = performance.now()
  raf = requestAnimationFrame(tick)
  if (!reduced) {
    started.value = true
    playing.value = true
    ctrlLease()
  }
})

onBeforeUnmount(() => {
  destroyed = true
  cancelAnimationFrame(raf)
  clearTimeout(ctrlTimer)
  audioRef.value?.pause()
  ro?.disconnect()
  io?.disconnect()
  document.removeEventListener('visibilitychange', onVis)
  document.removeEventListener('fullscreenchange', onFsChange)
  if (document.fullscreenElement === rootRef.value) document.exitFullscreen().catch(() => {})
})
</script>

<style scoped lang="scss">
// ───────────────────────── 基础与舞台 ─────────────────────────
.aif {
  --bg: #050a16;
  --blue: #4f8dff;
  --cyan: #7be0ff;
  --mint: #7fe0c3;
  --txt: #f3f7ff;
  --dim: rgba(196, 214, 246, 0.68);
  --line: rgba(120, 160, 255, 0.22);
  --ease: cubic-bezier(0.22, 1, 0.36, 1);

  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  container-type: inline-size;
  background: var(--bg);
  border-radius: 18px;
  overflow: hidden;
  outline: none;
  user-select: none;
  cursor: default;
  color: var(--txt);
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Segoe UI', sans-serif;
  box-shadow: 0 26px 64px -22px rgba(8, 22, 66, 0.55), 0 0 0 1px rgba(140, 170, 235, 0.24);

  &:focus-visible { box-shadow: 0 0 0 2px var(--blue), 0 26px 64px -22px rgba(8, 22, 66, 0.55); }
  &:fullscreen { border-radius: 0; box-shadow: none; background: #03060f; }
}

.aif-stage {
  position: absolute;
  top: 0;
  left: 0;
  width: 1280px;
  height: 720px;
  transform-origin: 0 0;
}

.aif-bg {
  position: absolute;
  inset: 0;
  background:
    radial-gradient(100% 75% at 78% 0%, rgba(38, 82, 190, 0.36) 0%, transparent 62%),
    radial-gradient(70% 65% at 8% 100%, rgba(20, 90, 160, 0.22) 0%, transparent 65%),
    linear-gradient(180deg, #070d1f 0%, #050a16 55%, #040812 100%);
}
.aif-glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(100px);
  opacity: 0.5;
  animation: aifDrift 16s ease-in-out infinite alternate;
  &.g1 { width: 560px; height: 560px; left: -160px; top: -200px; background: rgba(45, 100, 220, 0.3); }
  &.g2 { width: 520px; height: 520px; right: -180px; bottom: -220px; background: rgba(30, 140, 200, 0.22); animation-delay: -6s; }
  &.g3 { width: 420px; height: 420px; left: 46%; top: 34%; background: rgba(96, 72, 220, 0.16); animation-delay: -10s; }
}
.aif-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(118, 156, 255, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(118, 156, 255, 0.06) 1px, transparent 1px);
  background-size: 64px 64px;
  -webkit-mask-image: radial-gradient(ellipse 85% 80% at 50% 40%, #000 25%, transparent 95%);
  mask-image: radial-gradient(ellipse 85% 80% at 50% 40%, #000 25%, transparent 95%);
}
@keyframes aifDrift {
  from { transform: translate3d(0, 0, 0) scale(1); }
  to { transform: translate3d(44px, 28px, 0) scale(1.1); }
}
.aif-canvas { position: absolute; inset: 0; width: 1280px; height: 720px; pointer-events: none; }
.aif-grain {
  position: absolute;
  inset: 0;
  pointer-events: none;
  opacity: 0.05;
  mix-blend-mode: overlay;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='140' height='140'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='2'/%3E%3C/filter%3E%3Crect width='140' height='140' filter='url(%23n)' opacity='0.7'/%3E%3C/svg%3E");
}
.aif-vignette {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: radial-gradient(118% 96% at 50% 46%, transparent 56%, rgba(1, 4, 12, 0.52) 100%);
}

// ───────────────────────── 场景切换与通用元素 ─────────────────────────
.aif-scene {
  position: absolute;
  inset: 0;
  opacity: 0;
  visibility: hidden;
  transition: opacity 0.45s ease, visibility 0s linear 0.45s;
  &.is-on {
    opacity: 1;
    visibility: visible;
    transition: opacity 0.45s ease;
    animation: sceneIn 0.62s var(--ease) both;
  }
}
// 场景入场带方向：向后翻从右侧滑入、回退从左侧滑入，带极轻模糊淡入
@keyframes sceneIn {
  from { opacity: 0; transform: translate3d(var(--in-x, 26px), 0, 0) scale(0.992); filter: blur(3px); }
  to { opacity: 1; transform: translate3d(0, 0, 0) scale(1); filter: blur(0); }
}

// 章节切换顶部光带
.aif-cut {
  position: absolute;
  left: 0;
  top: 0;
  width: 100%;
  height: 3px;
  z-index: 20;
  pointer-events: none;
  transform-origin: left center;
  transform: scaleX(0);
  opacity: 0;
  background: linear-gradient(90deg, var(--blue), var(--cyan));
  &.is-run { animation: cutSweep 0.62s var(--ease) both; }
}
@keyframes cutSweep {
  0% { transform: scaleX(0); opacity: 0; }
  22% { opacity: 1; }
  100% { transform: scaleX(1); opacity: 0; }
}
.aif-kicker {
  margin: 0;
  font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
  font-size: 21px;
  font-weight: 600;
  letter-spacing: 0.26em;
  text-transform: uppercase;
  color: var(--dim);
}
.aif-head {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 46px;
  z-index: 3;

  // 标题前的引导短线：线先画出 → 标题 → 副信息 → 内容
  &::before {
    content: '';
    display: block;
    width: 44px;
    height: 3px;
    border-radius: 2px;
    margin-bottom: 16px;
    background: linear-gradient(90deg, var(--blue), var(--cyan));
    transform-origin: left center;
    transform: scaleX(0);
  }
}
.is-on .aif-head::before { animation: aifLineDraw 0.42s 0.04s var(--ease) both; }
.guide-line {
  position: absolute;
  left: 84px;
  top: 40px;
  display: block;
  width: 44px;
  height: 3px;
  border-radius: 2px;
  background: linear-gradient(90deg, var(--blue), var(--cyan));
  transform-origin: left center;
  transform: scaleX(0);
  z-index: 3;
}
.s-open.is-on .guide-line { animation: aifLineDraw 0.42s 0.04s var(--ease) both; }
.aif-hl {
  margin: 14px 0 0;
  font-size: 46px;
  font-weight: 800;
  letter-spacing: 0.005em;
  line-height: 1.28;
  background: linear-gradient(100deg, #f3f7ff 25%, #b3d4ff 70%, #7be0ff 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  opacity: 0;
  transform: translateY(22px);
}
.is-on .aif-hl { animation: aifRise 0.85s 0.12s var(--ease) both; }
.is-on .aif-head .aif-kicker { animation: aifFade 0.7s 0.05s both; }

@keyframes aifRise {
  from { opacity: 0; transform: translateY(22px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes aifFade {
  from { opacity: 0; }
  to { opacity: 1; }
}
@keyframes aifPop {
  from { opacity: 0; transform: translateY(16px) scale(0.94); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}
@keyframes aifMaskUp {
  from { transform: translateY(110%); }
  to { transform: translateY(0); }
}
@keyframes aifLineDraw {
  from { transform: scaleX(0); }
  to { transform: scaleX(1); }
}
@keyframes connFlow {
  from { transform: translateY(-2px); opacity: 0; }
  25% { opacity: 1; }
  to { transform: translateY(22px); opacity: 0; }
}
@keyframes aifSheen {
  from { background-position: 130% 0; }
  to { background-position: -30% 0; }
}

// ───────────────────────── S1 · 开场 ─────────────────────────
.s-open {
  .so-top {
    position: absolute;
    left: 80px;
    right: 80px;
    top: 56px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    opacity: 0;
  }
  .so-range {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 20px;
    letter-spacing: 0.16em;
    color: var(--dim);
  }
  .so-mid { position: absolute; left: 84px; top: 148px; right: 80px; }
  .so-name {
    margin: 0;
    overflow: hidden;
    padding-bottom: 14px;
    margin-bottom: -14px;
    font-size: 156px;
    font-weight: 850;
    line-height: 0.95;
    letter-spacing: -0.03em;

    span {
      display: inline-block;
      background: linear-gradient(105deg, #ffffff 18%, #cfe4ff 42%, #7bb9ff 60%, #ffffff 82%);
      background-size: 230% 100%;
      -webkit-background-clip: text;
      background-clip: text;
      -webkit-text-fill-color: transparent;
      filter: drop-shadow(0 0 46px rgba(90, 150, 255, 0.28));
      transform: translateY(110%);
    }
  }
  .so-cn {
    margin: 24px 0 0;
    font-size: 34px;
    font-weight: 500;
    letter-spacing: 0.16em;
    color: #d9e6ff;
    opacity: 0;

    i { font-style: normal; margin: 0 8px; color: var(--blue); }
  }
  .so-rule {
    display: block;
    width: 76px;
    height: 3px;
    border-radius: 2px;
    margin: 24px 0 20px;
    background: linear-gradient(90deg, var(--blue), var(--cyan));
    transform-origin: left center;
    transform: scaleX(0);
  }
  .so-l1, .so-l2 {
    margin: 0;
    font-size: 46px;
    font-weight: 750;
    line-height: 1.4;
    letter-spacing: 0.01em;
    color: #f5f8ff;
    opacity: 0;
    transform: translateY(18px);
  }
  .so-foot {
    position: absolute;
    left: 80px;
    bottom: 104px;
    display: flex;
    align-items: center;
    gap: 16px;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 19px;
    letter-spacing: 0.22em;
    color: var(--dim);
    opacity: 0;

    i { width: 4px; height: 4px; border-radius: 50%; background: var(--blue); }
  }
}
.s-open.is-on {
  .so-top { animation: aifFade 0.7s 0.1s both; }
  .so-name span { animation: aifMaskUp 1s 0.12s var(--ease) both, aifSheen 3.4s 0.5s ease both; }
  .so-cn { animation: aifRise 0.7s 0.45s var(--ease) both; }
  .so-rule { animation: aifLineDraw 0.7s 0.62s var(--ease) both; }
  .so-l1 { animation: aifRise 0.75s 0.8s var(--ease) both; }
  .so-l2 { animation: aifRise 0.75s 1.12s var(--ease) both; }
  .so-foot { animation: aifFade 0.9s 1.7s both; }
}

// ───────────────────────── S2 · 技术背景（四张能力卡逐张点亮） ─────────────────────────
.st-grid {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 194px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 18px 20px;
  z-index: 3;
}
.st-card {
  position: relative;
  padding: 24px 28px 22px;
  border-radius: 18px;
  background: rgba(13, 25, 54, 0.62);
  border: 1px solid var(--line);
  box-shadow: inset 0 1px 0 rgba(190, 215, 255, 0.08);
  overflow: hidden;
  opacity: 0;
  transform: translateY(24px);

  &::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 3px;
    background: var(--c, var(--blue));
    opacity: 0.85;
  }

  .st-top { display: flex; align-items: baseline; gap: 14px; }
  .st-no {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 20px;
    font-weight: 700;
    color: var(--c, var(--blue));
  }
  h3 { margin: 0; font-size: 34px; font-weight: 750; letter-spacing: 0.02em; }
  p {
    margin: 8px 0 0;
    font-size: 26px;
    line-height: 1.5;
    color: #c8d6ee;
    font-family: 'JetBrains Mono', 'Inter', monospace;
    letter-spacing: 0.01em;
  }
  p + p { margin-top: 0; }
}
.st-foot {
  position: absolute;
  left: 80px;
  right: 80px;
  bottom: 104px;
  margin: 0;
  font-size: 26px;
  letter-spacing: 0.03em;
  color: var(--dim);
  opacity: 0;
  z-index: 3;
}
.s-stack.is-on {
  // 每张卡间隔 ~0.8s 逐张点亮，前一张保持可见
  .st-card { animation: stCardIn 0.6s calc(0.35s + var(--i) * 0.8s) var(--ease) both; }
  .st-foot { animation: aifFade 0.65s 3.65s both; }
}
@keyframes stCardIn {
  0% { opacity: 0; transform: translateY(24px) scale(0.97); box-shadow: 0 0 0 rgba(90, 140, 255, 0); }
  55% { opacity: 1; transform: translateY(0) scale(1); box-shadow: 0 0 30px rgba(90, 140, 255, 0.3); }
  100% { opacity: 1; transform: translateY(0) scale(1); box-shadow: 0 0 0 rgba(90, 140, 255, 0); }
}

// ───────────────────────── S3 · 项目总览 ─────────────────────────
.s-overview {
  .ov-lead {
    margin: 14px 0 0;
    font-size: 27px;
    color: #b9c9e6;
    opacity: 0;
  }
}
.ov-grid {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 212px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  z-index: 3;
}
.ov-tile {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 158px;
  padding: 20px 22px 18px;
  border-radius: 16px;
  background: rgba(12, 24, 52, 0.6);
  border: 1px solid rgba(120, 160, 255, 0.18);
  border-left: 3px solid var(--c);
  opacity: 0;
  transform: translateY(20px) scale(0.97);

  .ov-top { display: flex; align-items: center; justify-content: space-between; }
  .ov-no {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 18px;
    font-weight: 700;
    letter-spacing: 0.08em;
    color: var(--c);
  }
  .ov-now {
    font-style: normal;
    font-size: 15px;
    font-weight: 600;
    padding: 2px 9px;
    border-radius: 999px;
    color: #052018;
    background: var(--c);
  }
  .ov-name { margin: 4px 0 0; font-size: 27px; font-weight: 750; line-height: 1.28; color: #f0f6ff; }
  .ov-tag { margin: 0; font-size: 22px; line-height: 1.4; color: #b9c9e6; }
}
.s-overview.is-on {
  .ov-lead { animation: aifRise 0.65s 0.32s var(--ease) both; }
  .ov-tile { animation: aifPop 0.5s calc(0.5s + var(--i) * 0.3s) var(--ease) both; }
}

// ───────────────────────── S4–S8 · 项目经历（左要点 + 右架构示意图） ─────────────────────────
.s-proj {
  .aif-kicker { margin-top: 0; }
  .pj-now {
    display: inline-block;
    margin-left: 14px;
    padding: 3px 12px;
    border-radius: 999px;
    font-style: normal;
    font-family: 'Inter', 'PingFang SC', sans-serif;
    font-size: 18px;
    font-weight: 600;
    letter-spacing: 0.06em;
    color: #052018;
    background: var(--pc);
    vertical-align: 2px;
  }
  .pj-wm {
    position: absolute;
    right: 40px;
    bottom: -64px;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 380px;
    font-weight: 800;
    line-height: 1;
    letter-spacing: -0.04em;
    color: rgba(120, 160, 255, 0.05);
    pointer-events: none;
    opacity: 0;
  }
  .aif-kicker { opacity: 0; }
}
.proj-grid {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 54px;
  bottom: 74px;
  display: grid;
  grid-template-columns: minmax(0, 1.08fr) 470px;
  gap: 44px;
  align-items: center;
  z-index: 3;
}
.proj-left { min-width: 0; }
.pj-guide {
  display: block;
  width: 44px;
  height: 3px;
  border-radius: 2px;
  margin-bottom: 16px;
  background: linear-gradient(90deg, var(--pc), color-mix(in srgb, var(--pc) 35%, transparent));
  transform-origin: left center;
  transform: scaleX(0);
}
.s-proj.is-on .pj-guide { animation: aifLineDraw 0.42s 0.04s var(--ease) both; }
.s-proj.is-p4 .proj-grid { grid-template-columns: minmax(0, 1fr) 520px; gap: 34px; }
.s-proj.is-p4 .pj-title { font-size: 40px; }
.pj-title {
  margin: 14px 0 0;
  font-size: 42px;
  font-weight: 850;
  line-height: 1.22;
  letter-spacing: -0.01em;
  background: linear-gradient(100deg, #ffffff 25%, #d4e6ff 70%, var(--pc) 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  opacity: 0;
  transform: translateY(18px);
}
.pj-tag {
  margin: 10px 0 0;
  font-size: 27px;
  color: #b9c9e6;
  letter-spacing: 0.02em;
  opacity: 0;
}
.pj-beats {
  margin-top: 26px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.pj-beat {
  display: grid;
  grid-template-columns: 172px 1fr;
  transition: background 0.3s ease, border-color 0.3s ease, transform 0.3s var(--ease), box-shadow 0.3s ease;
  align-items: center;
  gap: 16px;
  padding: 12px 16px;
  border-radius: 12px;
  background: rgba(12, 24, 52, 0.58);
  border: 1px solid rgba(120, 160, 255, 0.16);
  border-left: 3px solid var(--pc);
  opacity: 0;
  transform: translateX(-20px);

  b {
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, 'PingFang SC', monospace;
    font-size: 28px;
    font-weight: 800;
    letter-spacing: 0.01em;
    line-height: 1.15;
    color: var(--pc);
    white-space: nowrap;
    filter: drop-shadow(0 0 16px color-mix(in srgb, var(--pc) 38%, transparent));
  }
  span {
    font-size: 23px;
    line-height: 1.48;
    color: #dde8fc;
  }
}

// 架构示意图面板
.proj-diagram {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 24px 22px;
  border-radius: 20px;
  background: rgba(9, 18, 40, 0.62);
  border: 1px solid rgba(120, 160, 255, 0.2);
  box-shadow: inset 0 1px 0 rgba(190, 215, 255, 0.08), 0 18px 40px -22px rgba(2, 6, 20, 0.65);
  opacity: 0;
  transform: translateY(18px) scale(0.98);
}
.dg-title {
  margin: 0 0 14px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 19px;
  font-weight: 600;
  letter-spacing: 0.18em;
  color: var(--dim);
  text-align: center;
}
.dg-box {
  padding: 13px 14px;
  border-radius: 12px;
  background: rgba(20, 38, 78, 0.72);
  border: 1px solid rgba(130, 170, 255, 0.24);
  text-align: center;
  color: #e8f1ff;

  b { display: block; font-size: 23px; font-weight: 700; letter-spacing: 0.02em; }
  .dg-row, .dg-grid2, .dg-grid3 { margin-top: 10px; }
}
.dg-box.dg-accent {
  background: radial-gradient(120% 130% at 50% 0%, rgba(52, 104, 226, 0.42) 0%, rgba(12, 24, 54, 0.85) 100%);
  border-color: color-mix(in srgb, var(--pc) 55%, transparent);
  box-shadow: 0 0 28px color-mix(in srgb, var(--pc) 18%, transparent);
}
.dg-box.dg-slim { padding: 10px 12px; }
.dg-row { display: flex; gap: 8px; }
.dg-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.dg-grid3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
.dg-chip {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 8px 6px;
  border-radius: 8px;
  background: rgba(30, 52, 100, 0.55);
  border: 1px solid rgba(130, 170, 255, 0.2);
  font-size: 20px;
  line-height: 1.32;
  font-weight: 500;
  color: #cfe0ff;
  text-align: center;
}
.dg-row > .dg-chip { flex: 1; }
.dg-grid3 .dg-chip { font-size: 19px; }
.dg-box.dg-down { flex: 1; font-size: 20px; font-weight: 600; padding: 11px 6px; }
.dg-conn {
  position: relative;
  display: block;
  width: 2px;
  height: 20px;
  margin: 0 auto 6px;
  background: linear-gradient(180deg, rgba(123, 224, 255, 0.12), rgba(123, 224, 255, 0.8));

  &::before {
    content: '';
    position: absolute;
    left: -1.5px;
    top: 0;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--cyan);
    box-shadow: 0 0 8px rgba(123, 224, 255, 0.9);
    animation: connFlow 1.8s linear infinite;
  }

  &::after {
    content: '';
    position: absolute;
    left: 50%;
    bottom: -6px;
    transform: translateX(-50%);
    width: 0;
    height: 0;
    border-left: 5px solid transparent;
    border-right: 5px solid transparent;
    border-top: 7px solid rgba(123, 224, 255, 0.9);
  }
}
.dg-note {
  margin: 14px 0 0;
  text-align: center;
  font-size: 19px;
  line-height: 1.5;
  color: var(--dim);
  letter-spacing: 0.02em;
}
.dg-kb {
  margin-top: 12px;
  padding: 11px 14px;
  border-radius: 12px;
  background: rgba(18, 36, 70, 0.55);
  border: 1px dashed rgba(130, 170, 255, 0.32);
  text-align: center;

  b { display: block; font-size: 20px; font-weight: 700; color: #dbe8ff; }
  span { display: block; margin-top: 3px; font-size: 18px; color: var(--dim); }
}
.dg-stack { display: flex; flex-direction: column; gap: 8px; }
.dg-bar {
  display: grid;
  grid-template-columns: 34px 84px 1fr;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 10px;
  background: rgba(20, 38, 78, 0.62);
  border: 1px solid rgba(130, 170, 255, 0.2);

  em {
    font-style: normal;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 15px;
    font-weight: 700;
    color: var(--pc);
  }
  b { font-size: 21px; font-weight: 700; color: #eef5ff; }
  span { font-size: 18px; color: #b9c9e6; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
}

// Txing AI 真实界面三联窗
.p4-window {
  border-radius: 16px;
  overflow: hidden;
  background: #0b1224;
  border: 1px solid rgba(130, 168, 255, 0.26);
  box-shadow: 0 20px 46px -20px rgba(2, 6, 20, 0.7), inset 0 1px 0 rgba(190, 215, 255, 0.1);
}
.p4-bar {
  display: flex;
  align-items: center;
  gap: 7px;
  height: 36px;
  padding: 0 12px;
  background: rgba(9, 16, 36, 0.94);
  border-bottom: 1px solid rgba(130, 168, 255, 0.16);

  i { width: 9px; height: 9px; border-radius: 50%; background: rgba(150, 175, 230, 0.34); }
  i:nth-child(1) { background: #ff5f57; }
  i:nth-child(2) { background: #febc2e; }
  i:nth-child(3) { background: #28c840; }
  .p4-url {
    flex: 1;
    margin-left: 6px;
    padding: 3px 12px;
    border-radius: 7px;
    background: rgba(20, 34, 66, 0.72);
    border: 1px solid rgba(130, 168, 255, 0.16);
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 16px;
    color: #9fb3d8;
    text-align: center;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .p4-tag {
    flex-shrink: 0;
    padding: 2px 9px;
    border-radius: 6px;
    font-size: 15px;
    font-weight: 600;
    color: var(--cyan);
    border: 1px solid rgba(123, 224, 255, 0.34);
    background: rgba(80, 200, 255, 0.1);
  }
}
.p4-view {
  position: relative;
  height: 252px;
  background: #060b18;
  overflow: hidden;

  // 说明胶囊：小窗下的“可读信息层”，每次切图后淡入
  .p4-caption {
    position: absolute;
    left: 12px;
    top: 12px;
    z-index: 2;
    padding: 6px 14px;
    border-radius: 8px;
    font-size: 21px;
    font-weight: 700;
    letter-spacing: 0.01em;
    color: #f3f8ff;
    background: rgba(5, 10, 22, 0.86);
    border: 1px solid color-mix(in srgb, var(--pc) 62%, transparent);
    backdrop-filter: blur(4px);
  }
}
.p4-shot {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0;
  transform: scale(1.06);
  transition: opacity 0.45s ease, transform 2.4s linear;

  &.is-active {
    opacity: 1;
    transform: scale(1.16);
  }
  &.s0 { object-position: 68% 50%; }
  &.s1 { object-position: 50% 40%; }
  &.s2 { object-position: 52% 46%; }
}
.p4-note {
  margin: 14px 0 0;
  text-align: center;
  font-size: 19px;
  color: var(--dim);
  letter-spacing: 0.02em;
}
.s-proj.is-p4 .proj-diagram { padding: 22px 20px; }

.s-proj.is-on {
  .aif-kicker { animation: aifFade 0.55s 0.06s both; }
  .pj-title { animation: aifRise 0.65s 0.12s var(--ease) both; }
  .pj-tag { animation: aifRise 0.6s 0.36s var(--ease) both; }
  .pj-wm { animation: aifFade 1s 0.28s both; }
  .proj-diagram { animation: aifPop 0.7s 0.42s var(--ease) both; }
  // 要点逐条揭示：每 ~0.95s 一条，前一条保持（3 条约 3.3s 出齐）
  .pj-beat { animation: pjBeatIn 0.58s calc(0.8s + var(--i) * 0.95s) var(--ease) both; }
}
@keyframes pjBeatIn {
  0% { opacity: 0; transform: translateX(-20px) scale(0.985); background: rgba(12, 24, 52, 0.58); }
  55% { opacity: 1; transform: translateX(0) scale(1); background: rgba(30, 52, 104, 0.72); }
  100% { opacity: 1; transform: translateX(0) scale(1); background: rgba(12, 24, 52, 0.58); }
}
// 当前讲解中的要点与对应示意图模块同步高亮（JS 按场景时间切换 .is-active / .is-hot）
.pj-beat.is-active {
  background: rgba(34, 58, 116, 0.78);
  border-color: color-mix(in srgb, var(--pc) 45%, transparent);
  border-left-color: var(--pc);
  transform: translateX(4px);
  box-shadow: 0 0 26px color-mix(in srgb, var(--pc) 18%, transparent);
}
.proj-diagram [data-beat] {
  transition: border-color 0.35s ease, box-shadow 0.35s ease, transform 0.35s var(--ease);
}
.proj-diagram [data-beat].is-hot {
  border-color: var(--pc);
  box-shadow: 0 0 26px color-mix(in srgb, var(--pc) 34%, transparent);
  transform: scale(1.018);
}
.pj-wm { animation: wmDrift 9s 1.3s ease-in-out infinite alternate; }
@keyframes wmDrift {
  from { transform: translateX(0); }
  to { transform: translateX(-18px); }
}

// ───────────────────────── 核心亮点 · 总览帧「为什么选择我？」 ─────────────────────────
.hl-list {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 176px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  z-index: 3;
}
.hl-item {
  display: grid;
  grid-template-columns: 52px 320px 1fr;
  align-items: center;
  gap: 14px;
  padding: 11px 22px;
  border-radius: 12px;
  background: rgba(12, 24, 52, 0.5);
  border: 1px solid rgba(120, 160, 255, 0.16);
  border-left: 3px solid var(--c);
  opacity: 0;
  transform: translateY(16px);

  .hl-no {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 22px;
    font-weight: 700;
    letter-spacing: 0.04em;
    color: var(--c);
  }
  h3 { margin: 0; font-size: 30px; font-weight: 750; letter-spacing: 0.02em; color: #f1f6ff; }
  p { margin: 0; font-size: 22px; color: #aebfdc; }
}
.s-highlights.is-on {
  .hl-item { animation: aifRise 0.55s calc(0.3s + var(--i) * 0.3s) var(--ease) both; }
}

// ───────────────────────── 核心亮点 · 单独标题帧（打印式揭示） ─────────────────────────
.ht-guide {
  position: absolute;
  left: 96px;
  top: 56px;
  display: block;
  width: 48px;
  height: 3px;
  border-radius: 2px;
  background: linear-gradient(90deg, var(--pc), color-mix(in srgb, var(--pc) 30%, transparent));
  transform-origin: left center;
  transform: scaleX(0);
}
.s-hl-title.is-on .ht-guide { animation: aifLineDraw 0.45s 0.04s var(--ease) both; }
.ht-inner {
  position: absolute;
  left: 96px;
  right: 80px;
  top: 50%;
  transform: translateY(-54%);
  z-index: 2;

  .aif-kicker { opacity: 0; font-size: 22px; letter-spacing: 0.24em; }
}
.ht-title {
  margin: 16px 0 18px;
  font-size: 104px;
  font-weight: 850;
  line-height: 1.08;
  letter-spacing: -0.01em;

  span {
    display: inline-block;
    background: linear-gradient(100deg, #ffffff 28%, var(--pc) 100%);
    -webkit-background-clip: text;
    background-clip: text;
    -webkit-text-fill-color: transparent;
    clip-path: inset(0 100% 0 0);
    filter: drop-shadow(0 0 36px color-mix(in srgb, var(--pc) 26%, transparent));
  }
}
.ht-tag {
  margin: 0;
  font-size: 30px;
  color: #b9c9e6;
  letter-spacing: 0.04em;
  opacity: 0;
}
.ht-num {
  position: absolute;
  right: 44px;
  bottom: -70px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 420px;
  font-weight: 800;
  line-height: 1;
  letter-spacing: -0.04em;
  color: color-mix(in srgb, var(--pc) 10%, transparent);
  pointer-events: none;
  opacity: 0;
}
.s-hl-title.is-on {
  .aif-kicker { animation: aifFade 0.5s 0.1s both; }
  .ht-title span { animation: htPrint 0.5s 0.18s var(--ease) both; }
  .ht-tag { animation: aifRise 0.55s 0.55s var(--ease) both; }
  .ht-num { animation: aifFade 0.9s 0.2s both; }
}
@keyframes htPrint {
  from { clip-path: inset(0 100% 0 0); }
  to { clip-path: inset(0 0 0 0); }
}

// ───────────────────────── 核心亮点 · 01 全栈能力详情 ─────────────────────────
.s-fullstack .aif-hl { font-size: 44px; }
.fs-grid {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 190px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  z-index: 3;
}
.fs-card {
  padding: 18px 22px;
  border-radius: 14px;
  background: rgba(12, 24, 52, 0.58);
  border: 1px solid rgba(120, 160, 255, 0.16);
  border-left: 3px solid var(--c);
  opacity: 0;
  transform: translateY(18px) scale(0.97);

  .fs-top { display: flex; align-items: baseline; gap: 12px; }
  .fs-no {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 19px;
    font-weight: 700;
    color: var(--c);
  }
  h3 { margin: 0; font-size: 27px; font-weight: 750; color: #f0f6ff; letter-spacing: 0.01em; }
  .fs-line {
    margin: 8px 0 0;
    font-size: 19.5px;
    line-height: 1.4;
    color: #aebfdc;
    font-family: 'JetBrains Mono', 'Inter', monospace;
  }
  .fs-line + .fs-line { margin-top: 2px; }
}
.fs-foot {
  position: absolute;
  left: 80px;
  right: 80px;
  bottom: 104px;
  margin: 0;
  font-size: 27px;
  color: var(--dim);
  letter-spacing: 0.03em;
  opacity: 0;
  z-index: 3;
}
.s-fullstack.is-on {
  .fs-card { animation: aifPop 0.55s calc(0.35s + var(--i) * 0.34s) var(--ease) both; }
  .fs-foot { animation: aifFade 0.6s 2.5s both; }
}

// ───────────────────────── S8 · 抽象与治理 ─────────────────────────
.ab-flow {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 194px;
  height: 300px;
  display: flex;
  align-items: center;
  z-index: 3;
}
.ab-in {
  flex: 0 0 296px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.ab-chip {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 13px 18px;
  border-radius: 12px;
  background: rgba(16, 32, 68, 0.68);
  border: 1px solid rgba(120, 160, 255, 0.24);
  font-size: 26px;
  font-weight: 500;
  color: #dbe7fb;
  opacity: 0;
  transform: translateX(-22px);

  i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--cyan);
    box-shadow: 0 0 10px rgba(123, 224, 255, 0.8);
    flex-shrink: 0;
  }
}
.ab-mid {
  position: relative;
  flex: 0 0 360px;
  align-self: stretch;
  display: flex;
  align-items: center;
  justify-content: center;
}
.ab-line {
  position: absolute;
  top: 50%;
  height: 2px;
  width: 58px;
  margin-top: -1px;
  transform: scaleX(0);

  &::after {
    content: '';
    position: absolute;
    top: -2px;
    left: 0;
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--cyan);
    box-shadow: 0 0 8px rgba(123, 224, 255, 0.85);
    animation: lineFlow 1.6s linear infinite;
  }
}
@keyframes lineFlow {
  from { left: 0; opacity: 0; }
  20% { opacity: 1; }
  to { left: 100%; opacity: 0; }
}
.ab-line-l {
  left: -8px;
  transform-origin: right center;
  background: linear-gradient(90deg, transparent, rgba(123, 200, 255, 0.85));
}
.ab-line-r {
  right: -8px;
  transform-origin: left center;
  background: linear-gradient(90deg, rgba(123, 200, 255, 0.85), transparent);
}
.ab-core {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  width: 248px;
  padding: 28px 18px 24px;
  border-radius: 22px;
  text-align: center;
  background: radial-gradient(120% 130% at 50% 0%, rgba(52, 104, 226, 0.55) 0%, rgba(10, 22, 54, 0.88) 78%);
  border: 1px solid rgba(123, 224, 255, 0.45);
  box-shadow: 0 0 46px rgba(70, 140, 255, 0.34), inset 0 1px 0 rgba(255, 255, 255, 0.16);
  opacity: 0;
  transform: scale(0.92);

  b { font-size: 36px; font-weight: 800; letter-spacing: 0.06em; }
  i {
    font-style: normal;
    font-size: 20px;
    font-weight: 500;
    color: #afd0fb;
    letter-spacing: 0.02em;
  }

  &::after {
    content: '';
    position: absolute;
    inset: -1px;
    border-radius: 22px;
    border: 1px solid rgba(123, 224, 255, 0.5);
    animation: abPulse 2.6s ease-out infinite;
    pointer-events: none;
  }
}
@keyframes abPulse {
  0% { transform: scale(1); opacity: 0.7; }
  100% { transform: scale(1.18); opacity: 0; }
}
.ab-out {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding-left: 26px;
}
.ab-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 15px 20px;
  border-radius: 12px;
  background: rgba(12, 24, 52, 0.58);
  border: 1px solid rgba(120, 160, 255, 0.18);
  font-size: 27px;
  font-weight: 600;
  color: #e7f0ff;
  opacity: 0;
  transform: translateX(20px);

  em {
    font-style: normal;
    font-family: 'JetBrains Mono', Consolas, 'PingFang SC', monospace;
    font-size: 20px;
    font-weight: 600;
    color: var(--cyan);
    padding: 4px 10px;
    border-radius: 8px;
    background: rgba(80, 200, 255, 0.12);
    border: 1px solid rgba(123, 224, 255, 0.3);
    white-space: nowrap;
  }
}
.ab-stats {
  position: absolute;
  left: 80px;
  bottom: 104px;
  display: flex;
  align-items: flex-end;
  gap: 68px;
  z-index: 3;
}
.ab-stat {
  opacity: 0;
  transform: translateY(14px);

  b {
    display: block;
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: 46px;
    font-weight: 800;
    line-height: 1.1;
    letter-spacing: -0.02em;
    background: linear-gradient(100deg, #ffffff 20%, #9fd2ff 70%, #7be0ff 100%);
    -webkit-background-clip: text;
    background-clip: text;
    -webkit-text-fill-color: transparent;
  }
  span { display: block; margin-top: 6px; font-size: 23px; color: var(--dim); }
}
.s-abstract.is-on {
  // 逐拍：4 个入口（每 0.58s）→ 接口层 → 连线 → 3 个输出 → 3 个数据
  .ab-chip { animation: abChipIn 0.55s calc(0.3s + var(--i) * 0.32s) var(--ease) both; }
  .ab-core { animation: aifPop 0.7s 1.5s var(--ease) both; }
  .ab-line-l { animation: aifLineDraw 0.4s 1.7s var(--ease) both; }
  .ab-line-r { animation: aifLineDraw 0.4s 1.85s var(--ease) both; }
  .ab-item { animation: abItemIn 0.55s calc(2.0s + var(--i) * 0.35s) var(--ease) both; }
  .ab-stat { animation: aifRise 0.6s calc(3.55s + var(--i) * 0.18s) var(--ease) both; }
}
@keyframes abChipIn {
  from { opacity: 0; transform: translateX(-22px); }
  to { opacity: 1; transform: translateX(0); }
}
@keyframes abItemIn {
  from { opacity: 0; transform: translateX(20px); }
  to { opacity: 1; transform: translateX(0); }
}

// ───────────────────────── S9 · 从 0 到 1（逐行揭示） ─────────────────────────
.zr-list {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 170px;
  display: flex;
  flex-direction: column;
  z-index: 3;
}
.zr-row {
  display: flex;
  align-items: baseline;
  gap: 22px;
  padding: 5px 6px;
  border-bottom: 1px solid rgba(120, 160, 255, 0.14);
  opacity: 0;
  transform: translateX(-18px);

  b {
    flex: 0 0 130px;
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, 'PingFang SC', monospace;
    font-size: 32px;
    font-weight: 800;
    letter-spacing: -0.01em;
    color: #9fd2ff;
    white-space: nowrap;
  }
  span {
    font-size: 27px;
    line-height: 1.4;
    color: #e2ecff;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}
.zr-sum-line {
  position: absolute;
  left: 80px;
  bottom: 104px;
  margin: 0;
  font-size: 27px;
  color: #c8d6ee;
  opacity: 0;
  z-index: 3;

  b {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 42px;
    font-weight: 800;
    margin-right: 8px;
    background: linear-gradient(100deg, #ffffff 20%, #9fd2ff 70%, #7be0ff 100%);
    -webkit-background-clip: text;
    background-clip: text;
    -webkit-text-fill-color: transparent;
  }
}
.s-zero.is-on {
  .zr-row { animation: zrRowIn 0.55s calc(0.3s + var(--i) * 0.42s) var(--ease) both; }
  .zr-sum-line { animation: aifPop 0.65s 2.95s var(--ease) both; }
}
@keyframes zrRowIn {
  from { opacity: 0; transform: translateX(-18px); }
  to { opacity: 1; transform: translateX(0); }
}

// ───────────────────────── S10 · 疑难排障（单案例聚焦轮播，JS 驱动切换） ─────────────────────────
.db-stage { position: absolute; inset: 0; z-index: 3; }
.db-case {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 172px;
  bottom: 166px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 26px;
  padding: 34px 44px;
  border-radius: 22px;
  background: rgba(11, 23, 50, 0.6);
  border: 1px solid rgba(120, 160, 255, 0.18);
  border-left: 4px solid rgba(255, 196, 110, 0.85);
  opacity: 0;
  transform: translateY(20px) scale(0.985);
  transition: opacity 0.45s ease, transform 0.55s var(--ease);
  pointer-events: none;

  &.is-active {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
  // 例内顺序：问题 → 根因 → 修复，逐拍出现
  .db-step, .db-issue, .db-row {
    opacity: 0;
    transform: translateY(12px);
    transition: opacity 0.4s ease, transform 0.5s var(--ease);
  }
  &.is-active {
    .db-step { opacity: 1; transform: none; transition-delay: 0.05s; }
    .db-issue { opacity: 1; transform: none; transition-delay: 0.2s; }
    .db-row.r1 { opacity: 1; transform: none; transition-delay: 0.5s; }
    .db-row.r2 { opacity: 1; transform: none; transition-delay: 0.85s; }
  }
}
.db-step {
  margin: 0;
  font-family: 'JetBrains Mono', Consolas, 'PingFang SC', monospace;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 0.22em;
  color: var(--dim);

  span { opacity: 0.55; }
}
.db-issue {
  display: flex;
  align-items: center;
  gap: 14px;
  margin: 0;
  font-size: 50px;
  font-weight: 850;
  line-height: 1.25;
  letter-spacing: 0.01em;
  color: #f6f9ff;

  i {
    flex-shrink: 0;
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: #ffc46e;
    box-shadow: 0 0 14px rgba(255, 196, 110, 0.75);
  }
}
.db-row {
  display: flex;
  align-items: flex-start;
  gap: 18px;

  p {
    margin: 0;
    padding-top: 2px;
    font-size: 32px;
    line-height: 1.5;
    color: #dbe6fb;
  }
}
.db-label {
  flex-shrink: 0;
  padding: 4px 14px;
  border-radius: 8px;
  font-family: 'JetBrains Mono', Consolas, 'PingFang SC', monospace;
  font-size: 21px;
  font-weight: 700;
  letter-spacing: 0.06em;

  &.lb-cause {
    color: #ffd08a;
    background: rgba(255, 196, 110, 0.12);
    border: 1px solid rgba(255, 196, 110, 0.36);
  }
  &.lb-fix {
    color: var(--cyan);
    background: rgba(80, 200, 255, 0.12);
    border: 1px solid rgba(123, 224, 255, 0.34);
  }
}
.db-foot {
  position: absolute;
  left: 80px;
  right: 80px;
  bottom: 104px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  z-index: 4;

  p {
    margin: 0;
    font-size: 27px;
    color: var(--dim);
    letter-spacing: 0.02em;
    opacity: 0;
  }
  b {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 30px;
    color: var(--cyan);
    margin-right: 4px;
  }
}
.db-dots {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  opacity: 0;

  i {
    width: 24px;
    height: 4px;
    border-radius: 2px;
    background: rgba(140, 170, 240, 0.25);
    transition: background 0.35s ease, box-shadow 0.35s ease;

    &.is-on {
      background: var(--cyan);
      box-shadow: 0 0 10px rgba(123, 224, 255, 0.7);
    }
  }
}
.s-debug.is-on {
  .db-foot p { animation: aifFade 0.8s 0.75s both; }
  .db-dots { animation: aifFade 0.8s 0.75s both; }
}

// ───────────────────────── S11 · 为什么选择我（逐条出现） ─────────────────────────
.wy-list {
  position: absolute;
  left: 80px;
  right: 80px;
  top: 178px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  z-index: 3;
}
.wy-row {
  display: grid;
  grid-template-columns: 150px 1fr;
  align-items: center;
  gap: 20px;
  padding: 20px 26px;
  border-radius: 16px;
  background: rgba(12, 24, 52, 0.5);
  border: 1px solid rgba(120, 160, 255, 0.16);
  opacity: 0;
  transform: translateY(18px);

  b {
    font-size: 42px;
    font-weight: 800;
    letter-spacing: 0.08em;
    background: linear-gradient(100deg, #ffffff 25%, #9fd2ff 80%, #7be0ff 100%);
    -webkit-background-clip: text;
    background-clip: text;
    -webkit-text-fill-color: transparent;
  }
  span {
    font-size: 29px;
    line-height: 1.5;
    color: #dbe6fb;
  }
}
.s-why.is-on {
  // 每 1.05s 出现一条，给足阅读时间
  .wy-row { animation: aifRise 0.65s calc(0.45s + var(--i) * 1.05s) var(--ease) both; }
}

// ───────────────────────── S12 · 尾板 ─────────────────────────
.s-end {
  .se-wrap {
    position: absolute;
    inset: 0 0 40px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 0 80px;
  }
  .se-k {
    opacity: 0;
    letter-spacing: 0.3em;
  }
  .se-name {
    margin: 26px 0 0;
    overflow: hidden;
    padding-bottom: 12px;
    margin-bottom: -12px;
    font-size: 132px;
    font-weight: 850;
    line-height: 0.95;
    letter-spacing: -0.03em;

    span {
      display: inline-block;
      background: linear-gradient(105deg, #ffffff 20%, #cfe4ff 45%, #7bb9ff 65%, #ffffff 85%);
      background-size: 230% 100%;
      -webkit-background-clip: text;
      background-clip: text;
      -webkit-text-fill-color: transparent;
      filter: drop-shadow(0 0 42px rgba(90, 150, 255, 0.26));
      transform: translateY(110%);
    }
  }
  .se-cn {
    margin: 18px 0 0;
    font-size: 32px;
    font-weight: 500;
    letter-spacing: 0.18em;
    color: #d9e6ff;
    opacity: 0;
  }
  .se-line {
    margin: 30px 0 0;
    font-size: 27px;
    color: #b9c9e6;
    opacity: 0;
  }
  .se-next {
    margin: 26px 0 0;
    font-size: 24px;
    letter-spacing: 0.03em;
    color: #9fd2ff;
    opacity: 0;
  }
  .se-next2 {
    margin-top: 8px;
    font-size: 22px;
    color: #a9bcdd;
  }
  .se-foot {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 104px;
    text-align: center;
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 19px;
    letter-spacing: 0.24em;
    color: var(--dim);
    opacity: 0;
  }
}
.s-end.is-on {
  .se-k { animation: aifFade 0.7s 0.15s both; }
  .se-name span { animation: aifMaskUp 1.05s 0.25s var(--ease) both, aifSheen 3.4s 0.6s ease both; }
  .se-cn { animation: aifRise 0.75s 0.75s var(--ease) both; }
  .se-line { animation: aifRise 0.75s 1.05s var(--ease) both; }
  .se-next { animation: aifRise 0.7s 1.25s var(--ease) both; }
  .se-next2 { animation: aifRise 0.7s 1.45s var(--ease) both; }
  .se-foot { animation: aifFade 0.8s 1.8s both; }
}

// ───────────────────────── 播放控制条（容器查询适配紧凑宽度） ─────────────────────────
.aif-ctrl {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 10px 6px;
  background: linear-gradient(180deg, transparent, rgba(2, 5, 14, 0.86) 68%);
  transition: opacity 0.45s ease;
  cursor: default;
}
.ctrl-hide .aif-ctrl { opacity: 0; pointer-events: none; }
.aif-btn {
  flex: none;
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: rgba(230, 240, 255, 0.9);
  cursor: pointer;
  transition: background 0.25s ease, color 0.25s ease;

  &:hover { background: rgba(130, 168, 255, 0.2); color: #fff; }
  &:focus-visible { outline: 2px solid var(--cyan); outline-offset: 1px; }
}
.aif-track {
  position: relative;
  flex: 1;
  min-width: 40px;
  height: 16px;
  display: flex;
  align-items: center;
  cursor: pointer;
  touch-action: none;

  &::before {
    content: '';
    position: absolute;
    left: 0;
    right: 0;
    height: 3px;
    border-radius: 2px;
    background: rgba(160, 185, 240, 0.28);
    transition: height 0.15s ease;
  }
  &:hover::before { height: 6px; }
}
.aif-track-fill {
  position: absolute;
  left: 0;
  width: 0;
  height: 3px;
  border-radius: 2px;
  background: linear-gradient(90deg, var(--blue), var(--cyan));
  pointer-events: none;
  transition: height 0.15s ease;

  &::after {
    content: '';
    position: absolute;
    right: -6px;
    top: 50%;
    width: 11px;
    height: 11px;
    border-radius: 50%;
    background: #fff;
    transform: translateY(-50%) scale(0);
    transition: transform 0.18s var(--ease);
    box-shadow: 0 0 10px rgba(123, 224, 255, 0.7);
  }
}
.aif-track:hover .aif-track-fill {
  height: 6px;
  &::after { transform: translateY(-50%) scale(1); }
}
.aif-track-tip {
  position: absolute;
  bottom: 24px;
  transform: translateX(-50%);
  padding: 3px 8px;
  border-radius: 6px;
  background: rgba(10, 18, 40, 0.94);
  border: 1px solid rgba(130, 168, 255, 0.3);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  color: #e6f0ff;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.2s ease;
}
.aif-track:hover .aif-track-tip { opacity: 1; }
.aif-scene-name {
  flex: none;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: #cfe0ff;
  white-space: nowrap;
}
.aif-time {
  flex: none;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  color: rgba(206, 224, 255, 0.7);
  white-space: nowrap;

  b { color: #eef4ff; font-weight: 600; }
}

// 系统开启「减少动态效果」时：静帧展示开场画面，由用户点击播放
@media (prefers-reduced-motion: reduce) {
  // 只作用于舞台后代（不能覆盖 .aif-stage 自身的缩放 transform，否则画面被裁切）
  .aif.is-static .aif-stage * {
    animation: none !important;
    opacity: 1 !important;
    transform: none !important;
    transition: none !important;
  }
  .aif.is-static .aif-scene { visibility: hidden; opacity: 0; }
  .aif.is-static .aif-scene.is-on { visibility: visible; opacity: 1; }
  .aif.is-static .so-name span,
  .aif.is-static .se-name span { transform: none !important; }
  // 排障轮播：静帧模式只显示当前案例，避免三例叠字
  .aif.is-static .db-case { opacity: 0 !important; }
  .aif.is-static .db-case.is-active { opacity: 1 !important; }
  .aif.is-static .ab-core::after { display: none !important; }
  .aif.is-static .ht-title span { clip-path: none !important; }
  .aif.is-static .p4-shot { opacity: 0 !important; }
  .aif.is-static .p4-shot.is-active { opacity: 1 !important; }
  .aif.is-static .aif-cut { display: none !important; }
}

@container (max-width: 760px) {
  // 小窗下时间气泡会盖住场景脚注，隐藏气泡（时间仍显示在 .aif-time）
  .aif-track-tip { display: none; }
}
@container (max-width: 700px) {
  .aif-ctrl { padding: 10px 8px 5px; }
  .aif-btn { width: 26px; height: 26px; }
}
@container (max-width: 560px) {
  .aif-scene-name { display: none; }
  .aif-time { font-size: 11px; }
  .aif-btn { width: 27px; height: 27px; }
  .aif-ctrl { gap: 6px; padding: 22px 8px 7px; }
}
@container (max-width: 380px) {
  .aif-time { display: none; }
}

// 播完后的重播胶囊（不再用全屏遮罩遮住尾板与联系方式）
.aif-replay-chip {
  position: absolute;
  top: 12px;
  right: 14px;
  z-index: 11;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 9px 20px;
  border-radius: 999px;
  border: 1px solid rgba(130, 168, 255, 0.42);
  background: rgba(10, 18, 40, 0.86);
  backdrop-filter: blur(6px);
  color: #eaf2ff;
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 600;
  letter-spacing: 0.02em;
  cursor: pointer;
  box-shadow: 0 8px 24px rgba(2, 6, 20, 0.45);
  transition: border-color 0.25s ease, background 0.25s ease;

  &:hover { border-color: var(--cyan); background: rgba(20, 36, 76, 0.92); }
  &:focus-visible { outline: 2px solid var(--cyan); outline-offset: 2px; }
}
.aif-fade-enter-active,
.aif-fade-leave-active { transition: opacity 0.35s ease; }
.aif-fade-enter-from,
.aif-fade-leave-to { opacity: 0; }
</style>
