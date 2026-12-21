import { defineComponent, h } from 'vue'
import {
  TooltipProvider,
  TooltipRoot,
  TooltipTrigger,
  TooltipPortal,
  TooltipContent as TooltipContentPrimitive,
} from 'reka-ui'
import { cn } from '@/lib/utils'

export const Skeleton = defineComponent({
  name: 'Skeleton',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { attrs }) {
    return () =>
      h('div', {
        ...attrs,
        class: cn('animate-pulse rounded-md bg-muted', props.class),
      })
  },
})

export { TooltipProvider, TooltipRoot as Tooltip, TooltipTrigger }

export const TooltipContent = defineComponent({
  name: 'TooltipContent',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(TooltipPortal, null, {
        default: () =>
          h(
            TooltipContentPrimitive,
            {
              sideOffset: 6,
              ...attrs,
              class: cn(
                'z-50 overflow-hidden rounded-md bg-primary px-2.5 py-1 text-xs text-primary-foreground shadow-md animate-in fade-in-0 zoom-in-95',
                props.class
              ),
            },
            { default: () => slots.default?.() }
          ),
      })
  },
})
