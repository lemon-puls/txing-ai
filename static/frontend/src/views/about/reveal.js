// v-reveal 滚动入场指令：元素挂载即被 IntersectionObserver 托管，异步数据渲染的 v-for 卡片同样生效
// Scroll-reveal directive: shared IntersectionObserver, works for async v-for items too
const prefersReducedMotion = () =>
  typeof window !== 'undefined' &&
  window.matchMedia &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches

let observer = null

const getObserver = () => {
  if (!observer) {
    observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-revealed')
            observer.unobserve(entry.target)
          }
        }
      },
      { threshold: 0.08, rootMargin: '0px 0px -40px 0px' }
    )
  }
  return observer
}

export const vReveal = {
  mounted(el, binding) {
    el.classList.add('ab-reveal')
    const delay = Number(binding.value)
    if (delay > 0) el.style.transitionDelay = `${Math.min(delay, 600)}ms`
    if (prefersReducedMotion()) {
      el.classList.add('is-revealed')
      return
    }
    getObserver().observe(el)
  },
  unmounted(el) {
    observer?.unobserve(el)
  }
}
