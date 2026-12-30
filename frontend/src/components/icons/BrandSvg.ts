import { defineComponent, h, type PropType, type VNode } from 'vue'
import { brandOverride, type ModelBrand } from '@/utils/modelBrand'
import { BRAND_ICONS, type BrandIconEntry, type BrandIconId, type BrandSvgNode } from './brandIcons'

let brandSvgSeq = 0

function rewriteNodeAttrs(
  attrs: Record<string, string> | undefined,
  uid: string,
): Record<string, string> | undefined {
  if (!attrs) return undefined
  const next: Record<string, string> = {}
  for (const [key, value] of Object.entries(attrs)) {
    next[key] = value.includes('__UID__') ? value.split('__UID__').join(uid) : value
  }
  return next
}

function renderSvgNode(node: BrandSvgNode, uid: string): VNode {
  const attrs = rewriteNodeAttrs(node.attrs, uid)
  const children = node.children?.map((child) => renderSvgNode(child, uid))
  return h(node.tag, attrs, children)
}

export default defineComponent({
  name: 'BrandSvg',
  inheritAttrs: false,
  props: {
    iconId: {
      type: String,
      required: true,
    },
    override: Object as PropType<ModelBrand>,
    theme: String as PropType<'light' | 'dark'>,
    branded: {
      type: Boolean,
      default: true,
    },
  },
  setup(props, { attrs }) {
    const uid = `b-${++brandSvgSeq}-`

    return () => {
      const custom = props.override ?? brandOverride(props.iconId)
      const light = custom?.light_png
      const dark = custom?.dark_png || light
      const entry: BrandIconEntry | undefined = Object.prototype.hasOwnProperty.call(BRAND_ICONS, props.iconId)
        ? BRAND_ICONS[props.iconId as BrandIconId] : undefined
      const variant = props.branded
        ? (entry?.color ?? entry?.mono)
        : (entry?.mono ?? entry?.color)
      if (!variant && !light) return null
      const artwork = () => variant?.children
        .filter(node => !props.theme || !node.attrs?.class?.includes('dark:') ||
          node.attrs.class === (props.theme === 'dark' ? 'hidden dark:block' : 'dark:hidden'))
        .map(node => renderSvgNode(props.theme && node.attrs?.class?.includes('dark:')
          ? { ...node, attrs: { ...node.attrs, class: '' } } : node, uid))
      const image = (src: string) => h('image', {
        href: src, width: '100%', height: '100%', preserveAspectRatio: 'xMidYMid meet',
      })
      const source = props.theme === 'dark' ? dark : light
      const contents = !props.theme && dark && light !== dark
        ? [h('g', { class: 'dark:hidden' }, light ? [image(light)] : artwork()),
           h('g', { class: 'hidden dark:block' }, [image(dark)])]
        : source ? [image(source)] : artwork()

      const svgAttrs: Record<string, unknown> = {
        xmlns: 'http://www.w3.org/2000/svg',
        viewBox: light ? '0 0 32 32' : variant?.viewBox,
        'aria-hidden': 'true',
        ...(!light && variant?.attrs),
        ...attrs,
        'data-brand': props.iconId,
        class: [props.branded && !props.theme ? 'text-black dark:text-white' : '', attrs.class],
        style: [props.theme ? { color: props.theme === 'dark' ? '#fff' : '#000' } : null, attrs.style],
      }

      return h(
        'svg',
        svgAttrs,
        contents,
      )
    }
  },
})
