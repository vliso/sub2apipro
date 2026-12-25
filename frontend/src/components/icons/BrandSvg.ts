import { defineComponent, h, type PropType, type VNode } from 'vue'
import { BRAND_ICONS, type BrandIconId, type BrandSvgNode } from './brandIcons'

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
  props: {
    iconId: {
      type: String as PropType<BrandIconId>,
      required: true,
    },
    branded: {
      type: Boolean,
      default: true,
    },
  },
  setup(props, { attrs }) {
    const uid = `b-${++brandSvgSeq}-`

    return () => {
      const entry = BRAND_ICONS[props.iconId]
      const variant = props.branded
        ? (entry?.color ?? entry?.mono)
        : (entry?.mono ?? entry?.color)
      if (!variant) return null

      const svgAttrs: Record<string, unknown> = {
        xmlns: 'http://www.w3.org/2000/svg',
        viewBox: variant.viewBox,
        'aria-hidden': 'true',
        ...(variant.attrs ?? {}),
        ...attrs,
      }

      return h(
        'svg',
        svgAttrs,
        variant.children.map((child) => renderSvgNode(child, uid)),
      )
    }
  },
})
