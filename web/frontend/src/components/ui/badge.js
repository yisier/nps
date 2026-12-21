import { defineComponent, h } from 'vue'
import { cva } from 'class-variance-authority'
import { cn } from '@/lib/utils'

export const badgeVariants = cva(
  'inline-flex w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-full border px-2 py-0.5 text-[11px] font-medium whitespace-nowrap transition-[color,box-shadow]',
  {
    variants: {
      variant: {
        default: 'border-transparent bg-primary text-primary-foreground',
        secondary: 'border-transparent bg-secondary text-secondary-foreground',
        destructive: 'border-transparent bg-destructive text-white',
        outline: 'text-foreground',
        success: 'border-emerald-200 bg-emerald-50 text-emerald-700',
        muted: 'border-border bg-muted text-muted-foreground',
        warning: 'border-amber-200 bg-amber-50 text-amber-700',
        info: 'border-blue-200 bg-blue-50 text-blue-700',
      },
    },
    defaultVariants: { variant: 'default' },
  }
)

export const Badge = defineComponent({
  name: 'Badge',
  inheritAttrs: false,
  props: {
    variant: { type: String, default: 'default' },
    class: { type: [String, Array, Object], default: undefined },
  },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        'span',
        {
          ...attrs,
          class: cn(badgeVariants({ variant: props.variant }), props.class),
        },
        slots.default?.()
      )
  },
})
