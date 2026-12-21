import { defineComponent, h } from 'vue'
import {
  AlertDialogRoot,
  AlertDialogTrigger as AlertDialogTriggerPrimitive,
  AlertDialogPortal,
  AlertDialogOverlay as AlertDialogOverlayPrimitive,
  AlertDialogContent as AlertDialogContentPrimitive,
  AlertDialogCancel as AlertDialogCancelPrimitive,
  AlertDialogAction as AlertDialogActionPrimitive,
  AlertDialogTitle as AlertDialogTitlePrimitive,
  AlertDialogDescription as AlertDialogDescriptionPrimitive,
} from 'reka-ui'
import { cn } from '@/lib/utils'
import { buttonVariants } from './button'

export const AlertDialog = AlertDialogRoot
export const AlertDialogTrigger = AlertDialogTriggerPrimitive

export const AlertDialogContent = defineComponent({
  name: 'AlertDialogContent',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(AlertDialogPortal, null, {
        default: () => [
          h(AlertDialogOverlayPrimitive, {
            class:
              'fixed inset-0 z-50 bg-black/40 backdrop-blur-[1px] data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0',
          }),
          h(
            AlertDialogContentPrimitive,
            {
              ...attrs,
              class: cn(
                'fixed top-1/2 left-1/2 z-50 grid w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 gap-4 rounded-xl border bg-background p-6 shadow-lg duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:zoom-out-95 data-[state=open]:zoom-in-95',
                props.class
              ),
            },
            { default: () => slots.default?.() }
          ),
        ],
      })
  },
})

export const AlertDialogTitle = defineComponent({
  name: 'AlertDialogTitle',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots }) {
    return () =>
      h(
        AlertDialogTitlePrimitive,
        { class: cn('text-base font-semibold', props.class) },
        { default: () => slots.default?.() }
      )
  },
})

export const AlertDialogDescription = defineComponent({
  name: 'AlertDialogDescription',
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots }) {
    return () =>
      h(
        AlertDialogDescriptionPrimitive,
        { class: cn('text-sm text-muted-foreground', props.class) },
        { default: () => slots.default?.() }
      )
  },
})

export const AlertDialogAction = defineComponent({
  name: 'AlertDialogAction',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        AlertDialogActionPrimitive,
        {
          ...attrs,
          class: cn(buttonVariants({ variant: 'default' }), props.class),
        },
        { default: () => slots.default?.() }
      )
  },
})

export const AlertDialogCancel = defineComponent({
  name: 'AlertDialogCancel',
  inheritAttrs: false,
  props: { class: { type: [String, Array, Object], default: undefined } },
  setup(props, { slots, attrs }) {
    return () =>
      h(
        AlertDialogCancelPrimitive,
        {
          ...attrs,
          class: cn(buttonVariants({ variant: 'outline' }), 'mt-0', props.class),
        },
        { default: () => slots.default?.() }
      )
  },
})
