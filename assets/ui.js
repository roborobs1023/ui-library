/**
 * ui.js — the library's only script.
 *
 * It is an ES module loaded by ui.Links (or your own <script type="module">).
 * It does eleven small things that CSS cannot:
 *
 * 1. Initialises the Open Props UI toast manager and indeterminate checkboxes
 *    (both need JavaScript-only DOM APIs), and re-applies indeterminate
 *    checkboxes after htmx swaps in new markup.
 * 2. Provides an invoker-commands fallback for browsers without
 *    `command`/`commandfor` support, so dialog, popover and toast triggers work
 *    there too. Browsers with native support are left alone.
 * 3. Implements `data-ui-busy`, which sets aria-busy on a target while a form
 *    submits. Open Props UI renders a spinner for [aria-busy="true"].
 * 4. Keeps a `Range`'s <output> in step with its input; OPUI has no script for
 *    it, so the number would stay at its server-rendered value.
 * 5. Handles tooltip click-to-pin and WCAG 1.4.13 dismissal: a click keeps
 *    a hint open, a second click or Escape closes it, and it stays hidden
 *    until hover and focus leave the tooltip.
 * 6. Remembers the collapsed state of the block sidebar icon rail across
 *    page loads and htmx swaps. Without this script the checkbox still works
 *    for the current page.
 * 7. Keeps block sidebar popovers and submenu dropdowns inside the viewport,
 *    places them next to their trigger when CSS anchor positioning is not
 *    supported, repositions open ones after htmx swaps, and keeps dropdown
 *    aria-expanded in step.
 * 8. Returns focus to a DataTable Columns button after a hide or show link
 *    swaps the table.
 * 9. Positions Popover and DropdownMenu panels inside the viewport, keeps
 *    their trigger aria-expanded in step, gives DropdownMenu arrow-key
 *    navigation, and closes a menu after an item is chosen.
 * 10. Keeps the block Resource List Page bulk action bar in step with the
 *     selected row checkboxes, including after htmx swaps.
 * 11. Filters and selects Combobox options with keyboard support, and resizes
 *     Resizable panels by pointer drag or separator keys, including after htmx
 *     swaps.
 *
 * `ToastManager` renders #toast-manager without OPUI's `popover` attribute, so
 * there is no popover to open here; ui.css keeps the container displayed. See
 * the note in assets/ui.css.
 *
 * No dependencies, no build step, no globals.
 */

import { initCheckbox, activateIndeterminate } from "./opui-checkbox.js"
import { initToastManager } from "./opui-toast.js"

// CommandEvent only exists where invoker commands are implemented; checking the
// reflected properties too avoids trusting a partial implementation.
const HAS_INVOKER_COMMANDS = typeof window.CommandEvent === "function" && "command" in HTMLButtonElement.prototype
const BUSY_SELECTOR = "form[data-ui-busy]"

/*
 * OPUI's toast module binds its `command` listener with
 * document.getElementById("toast-manager") at import time. If the manager is
 * not in the served markup yet the module binds nothing and toasts are
 * silently dropped, so ToastManager must be rendered with the page.
 */
function initToasts() {
  initToastManager()
}



function scanIndeterminate() {
  activateIndeterminate()
}

function initSwapHooks() {
  // htmx 4 event names: htmx:after:swap for swaps, htmx:after:process after new
  // content is initialised. Both can introduce checkboxes.
  document.addEventListener("htmx:after:swap", scanIndeterminate)
  document.addEventListener("htmx:after:process", scanIndeterminate)
}

function dispatchCommand(target, command, source) {
  const event = new Event("command", { bubbles: true })
  event.command = command
  event.source = source
  target.dispatchEvent(event)
}

function runBuiltInCommand(target, command) {
  if (target instanceof HTMLDialogElement) {
    switch (command) {
      case "show-modal":
        target.showModal()
        break
      case "show":
        target.show()
        break
      case "close":
      case "request-close":
        target.close()
        break
    }
    return
  }
  if (!(target instanceof HTMLElement) || typeof target.showPopover !== "function") return
  switch (command) {
    case "show-popover":
      if (!target.matches(":popover-open")) target.showPopover()
      break
    case "hide-popover":
      if (target.matches(":popover-open")) target.hidePopover()
      break
    case "toggle-popover":
      target.togglePopover()
      break
  }
}

/*
 * Fallback for browsers without Invoker Commands: reproduce the effects a
 * native trigger has, dispatch the `command` event (so OPUI's toast manager
 * receives it) and run the built-in dialog and popover methods.
 *
 * The trigger does not have to be a <button>: any element carrying commandfor
 * works here, which is also how the fallback is tested.
 *
 * The work is deferred by one task and skipped if the target already received a
 * `command` event, so a browser that does implement invoker commands cannot
 * fire twice when the feature test above is wrong.
 */
function popoverOpen(el) {
  try {
    return typeof el?.matches === "function" && el.matches(":popover-open")
  } catch {
    return false
  }
}

// A pointer press on a trigger can light-dismiss its open popover before the
// click fires. Remember which triggers had an open target so the fallback and
// the tooltip click toggle below know the popover was open on press.
const openOnPress = new WeakSet()

function initInvokerFallback() {
  if (HAS_INVOKER_COMMANDS) return
  document.addEventListener(
    "pointerdown",
    (event) => {
      const trigger = event.target.closest?.("[commandfor]")
      if (!trigger) return
      openOnPress.delete(trigger)
      const target = document.getElementById(trigger.getAttribute("commandfor"))
      if (popoverOpen(target)) openOnPress.add(trigger)
    },
    true,
  )
  document.addEventListener("click", (event) => {
    if (event.defaultPrevented) return
    const trigger = event.target.closest?.("[commandfor]")
    if (!trigger) return
    const target = document.getElementById(trigger.getAttribute("commandfor"))
    if (!target) return
    const command = trigger.getAttribute("command") || ""
    const wasOpen = event.detail > 0 && openOnPress.delete(trigger)
    let handled = false
    const onCommand = () => {
      handled = true
    }
    target.addEventListener("command", onCommand, { once: true })
    setTimeout(() => {
      target.removeEventListener("command", onCommand)
      if (handled) return
      if (command === "toggle-popover" && wasOpen && !popoverOpen(target)) return
      dispatchCommand(target, command, trigger)
      runBuiltInCommand(target, command)
    }, 0)
  })
}

/*
 * OPUI renders the range value in an <output> but has no script to keep it in
 * step with the input, so the number would stay at its server-rendered value.
 * Delegated, so ranges swapped in by htmx work without re-initialisation.
 */
function initRangeOutput() {
  document.addEventListener("input", (event) => {
    const input = event.target
    if (!(input instanceof HTMLInputElement) || input.type !== "range") return
    const output = input.closest(".ui-range")?.querySelector("output")
    if (!output) return
    output.textContent = input.value + (output.dataset.uiSuffix || "")
  })
}

function busyTarget(form) {
  const selector = form.getAttribute("data-ui-busy")
  if (!selector) return form
  return document.querySelector(selector)
}

function clearBusy() {
  document.querySelectorAll('[aria-busy="true"]').forEach((el) => {
    if (el.closest("[data-ui-busy], form[data-ui-busy]") || el.matches("[data-ui-busy-target]")) {
      el.removeAttribute("aria-busy")
    }
  })
}

function initBusy() {
  document.addEventListener(
    "submit",
    (event) => {
      const form = event.target
      if (!(form instanceof HTMLFormElement) || !form.matches(BUSY_SELECTOR)) return
      const target = busyTarget(form)
      if (target) target.setAttribute("aria-busy", "true")
    },
    true,
  )

  document.addEventListener("htmx:after:request", clearBusy)
  document.addEventListener("htmx:response:error", clearBusy)
  document.addEventListener("htmx:error", clearBusy)
  document.addEventListener("pageshow", clearBusy)
  document.addEventListener("reset", clearBusy)
}

const TOOLTIP_SELECTOR = ".ui-tooltip"
const TOOLTIP_HINT_SELECTOR = ":scope > .ui-anchor-floating[popover]"
const TOOLTIP_DISMISSED = "data-ui-tooltip-dismissed"
const pinnedHints = new WeakSet()

function tooltipHint(root) {
  return root.querySelector(TOOLTIP_HINT_SELECTOR)
}

function tooltipFrom(target) {
  return target?.closest?.(TOOLTIP_SELECTOR)
}

function relatedInside(root, event) {
  return event.relatedTarget instanceof Node && root.contains(event.relatedTarget)
}

function releaseDismissed(root) {
  if (root.matches(":hover, :focus-within")) return
  root.removeAttribute(TOOLTIP_DISMISSED)
  const hint = tooltipHint(root)
  if (hint && !popoverOpen(hint)) pinnedHints.delete(hint)
}

function anchorHint(trigger) {
  const root = trigger.closest?.(".ui-anchor")
  const hint = root?.querySelector(TOOLTIP_HINT_SELECTOR)
  if (!hint || hint.id !== trigger.getAttribute("commandfor")) return null
  return { root, hint }
}

/*
 * Tooltips and hover anchors meet WCAG 1.4.13: Escape dismisses a showing
 * hint without moving hover or focus, and the dismissed state clears only
 * after both leave the tooltip. AnchorTrigger uses show-popover, so a click
 * keeps a hovered hint open; a second click hides it. In the invoker fallback
 * a pointer press may light-dismiss an open popover first, so a closed hint
 * that was open on press counts as that second click instead of reopening.
 */
function initTooltipAccessibility() {
  document.addEventListener(
    "click",
    (event) => {
      if (event.defaultPrevented) return
      const trigger = event.target.closest?.("[interestfor][commandfor]")
      if (!trigger || trigger.getAttribute("command") !== "show-popover") return
      const found = anchorHint(trigger)
      if (!found) return
      const { root, hint } = found
      const lightDismissed = openOnPress.delete(trigger) && !popoverOpen(hint)
      if (!pinnedHints.has(hint) && !lightDismissed) {
        pinnedHints.add(hint)
        if (root.matches(TOOLTIP_SELECTOR)) root.removeAttribute(TOOLTIP_DISMISSED)
        return
      }
      event.preventDefault()
      pinnedHints.delete(hint)
      if (typeof hint.hidePopover === "function" && popoverOpen(hint)) {
        hint.hidePopover()
      }
      if (root.matches(TOOLTIP_SELECTOR) && root.matches(":hover, :focus-within")) {
        root.setAttribute(TOOLTIP_DISMISSED, "true")
      }
    },
    true,
  )

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || event.defaultPrevented) return
    document.querySelectorAll(TOOLTIP_SELECTOR).forEach((root) => {
      const hint = tooltipHint(root)
      const isOpen = popoverOpen(hint)
      const hoverOrFocus = root.matches(":hover, :focus-within")
      if (!hoverOrFocus && !isOpen) return
      if (hint) pinnedHints.delete(hint)
      if (hoverOrFocus) root.setAttribute(TOOLTIP_DISMISSED, "true")
      if (isOpen && typeof hint.hidePopover === "function") {
        hint.hidePopover()
      }
    })
  })

  // Pointer left the tooltip: clear the dismissal unless focus is still inside.
  document.addEventListener("pointerout", (event) => {
    const root = tooltipFrom(event.target)
    if (!root || relatedInside(root, event)) return
    releaseDismissed(root)
  })

  // Focus left the tooltip: clear the dismissal unless the pointer still hovers.
  document.addEventListener("focusout", (event) => {
    const root = tooltipFrom(event.target)
    if (!root || relatedInside(root, event)) return
    releaseDismissed(root)
  })

  document.addEventListener(
    "toggle",
    (event) => {
      const hint = event.target
      if (!(hint instanceof Element) || !hint.matches(".ui-anchor-floating[popover]")) return
      if (event.newState === "closed") pinnedHints.delete(hint)
      const root = tooltipFrom(hint)
      if (!root) return
      if (event.newState === "open") {
        root.removeAttribute(TOOLTIP_DISMISSED)
      } else if (event.newState === "closed" && root.matches(":hover, :focus-within")) {
        // A second click or key press closes the pinned hint while hover or
        // focus stays on the trigger, so mark it dismissed until both leave.
        root.setAttribute(TOOLTIP_DISMISSED, "true")
      }
    },
    true,
  )
}

const SIDEBAR_RAIL_KEY = "ui-sidebar-rail-collapsed"

function sidebarRailInputs() {
  return document.querySelectorAll(".ui-block-sidebar-rail-input")
}

function applySidebarRail() {
  let collapsed = false
  try {
    collapsed = window.localStorage.getItem(SIDEBAR_RAIL_KEY) === "true"
  } catch {
    return
  }
  if (!collapsed) return
  sidebarRailInputs().forEach((input) => {
    if (input instanceof HTMLInputElement) input.checked = true
  })
}

function initSidebarRail() {
  applySidebarRail()
  document.addEventListener("change", (event) => {
    const input = event.target
    if (!(input instanceof HTMLInputElement) || !input.matches(".ui-block-sidebar-rail-input")) return
    sidebarRailInputs().forEach((other) => {
      if (other instanceof HTMLInputElement) other.checked = input.checked
    })
    try {
      window.localStorage.setItem(SIDEBAR_RAIL_KEY, String(input.checked))
    } catch {
      // Storage can be blocked; the checkbox still works for this page.
    }
  })
  document.addEventListener("htmx:after:swap", applySidebarRail)
  document.addEventListener("htmx:after:process", applySidebarRail)
}

const SIDEBAR_POPOVER_SELECTOR = ".ui-block-sidebar-popover"
const SIDEBAR_DROPDOWN_SELECTOR = ".ui-block-sidebar-dropdown"
const SIDEBAR_POPOVER_MARGIN = 8

function sidebarPopoverTrigger(popover) {
  const anchor = popover.closest(".ui-block-sidebar-popover-anchor")
  const trigger = anchor?.querySelector(":scope > [commandfor]")
  return trigger instanceof HTMLElement ? trigger : null
}

function openSidebarPopovers() {
  try {
    return document.querySelectorAll(SIDEBAR_POPOVER_SELECTOR + ":popover-open")
  } catch {
    return []
  }
}

function positionSidebarPopover(popover) {
  if (!(popover instanceof HTMLElement) || !popover.matches(SIDEBAR_POPOVER_SELECTOR)) return
  const trigger = sidebarPopoverTrigger(popover)
  if (!trigger) return
  const margin = SIDEBAR_POPOVER_MARGIN
  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const viewportHeight = document.documentElement.clientHeight || window.innerHeight
  const rect = trigger.getBoundingClientRect()
  const dropdown = popover.matches(SIDEBAR_DROPDOWN_SELECTOR)
  const maxWidth = Math.max(0, viewportWidth - margin * 2)
  popover.style.maxInlineSize = dropdown
    ? "min(20rem, " + Math.round(maxWidth) + "px)"
    : Math.round(maxWidth) + "px"
  const width = Math.min(popover.offsetWidth, maxWidth)
  if (dropdown && window.matchMedia("(min-width: 48rem)").matches) {
    const maxHeight = Math.max(0, viewportHeight - margin * 2)
    const height = Math.min(popover.scrollHeight, maxHeight)
    let left = rect.right + margin
    if (left + width > viewportWidth - margin) {
      const leftSide = rect.left - margin - width
      left = leftSide >= margin ? leftSide : Math.max(margin, viewportWidth - margin - width)
    }
    const top = Math.max(margin, Math.min(rect.top, viewportHeight - margin - height))
    popover.style.position = "fixed"
    popover.style.inset = "auto"
    popover.style.top = Math.round(top) + "px"
    popover.style.left = Math.round(left) + "px"
    popover.style.maxBlockSize = Math.round(maxHeight) + "px"
    return
  }
  const height = popover.scrollHeight
  const belowTop = rect.bottom + margin
  const belowSpace = viewportHeight - belowTop - margin
  const aboveSpace = rect.top - margin * 2
  let top = belowTop
  let space = belowSpace
  if (height > belowSpace) {
    if (height <= aboveSpace) {
      space = aboveSpace
      top = rect.top - margin - height
    } else if (aboveSpace > belowSpace) {
      space = aboveSpace
      top = margin
    }
  }
  if (space < 0) space = 0
  const left = Math.max(margin, Math.min(rect.right - width, viewportWidth - margin - width))
  popover.style.position = "fixed"
  popover.style.inset = "auto"
  popover.style.top = Math.round(top) + "px"
  popover.style.left = Math.round(left) + "px"
  popover.style.maxBlockSize = Math.round(space) + "px"
}

let sidebarPopoverFrame = 0

function positionOpenSidebarPopovers() {
  if (sidebarPopoverFrame) return
  sidebarPopoverFrame = window.requestAnimationFrame(() => {
    sidebarPopoverFrame = 0
    openSidebarPopovers().forEach(positionSidebarPopover)
  })
}

function initSidebarPopovers() {
  document.addEventListener(
    "toggle",
    (event) => {
      const popover = event.target
      if (!(popover instanceof HTMLElement) || !popover.matches(SIDEBAR_POPOVER_SELECTOR)) return
      const trigger = sidebarPopoverTrigger(popover)
      if (trigger && trigger.hasAttribute("aria-expanded")) {
        trigger.setAttribute("aria-expanded", event.newState === "open" ? "true" : "false")
      }
      if (event.newState === "open") positionSidebarPopover(popover)
    },
    true,
  )
  document.addEventListener("click", (event) => {
    const target = event.target
    if (!(target instanceof Element)) return
    const link = target.closest(SIDEBAR_DROPDOWN_SELECTOR + " a")
    if (!link) return
    const popover = link.closest(SIDEBAR_DROPDOWN_SELECTOR)
    if (popover instanceof HTMLElement && popoverOpen(popover) && typeof popover.hidePopover === "function") {
      popover.hidePopover()
    }
  })
  window.addEventListener("resize", positionOpenSidebarPopovers, { passive: true })
  window.addEventListener(
    "scroll",
    (event) => {
      if (event.target instanceof Element && event.target.matches(SIDEBAR_POPOVER_SELECTOR)) return
      positionOpenSidebarPopovers()
    },
    { capture: true, passive: true },
  )
  // A swap elsewhere in the page can move a trigger while its popover stays
  // open. Reposition after htmx swaps new markup in.
  document.addEventListener("htmx:after:swap", positionOpenSidebarPopovers)
  document.addEventListener("htmx:after:process", positionOpenSidebarPopovers)
}

const FLOATING_POPOVER_ANCHOR_SELECTOR = ".ui-popover-anchor, .ui-dropdown-anchor, .ui-combobox"
const FLOATING_POPOVER_SELECTOR = ".ui-popover, .ui-dropdown-menu, .ui-combobox-panel"
const FLOATING_MENU_SELECTOR = ".ui-dropdown-menu"
const COMBOBOX_SELECTOR = ".ui-combobox"
const COMBOBOX_PANEL_SELECTOR = ".ui-combobox-panel"
const FLOATING_POPOVER_MARGIN = 8

function floatingPopoverAnchor(popover) {
  return popover.closest(FLOATING_POPOVER_ANCHOR_SELECTOR)
}

function floatingPopoverTrigger(popover) {
  const anchor = floatingPopoverAnchor(popover)
  if (!anchor) return null
  const trigger = anchor.querySelector("[commandfor]")
  return trigger instanceof HTMLElement ? trigger : null
}

function openFloatingPopovers() {
  try {
    return document.querySelectorAll(FLOATING_POPOVER_SELECTOR + ":popover-open")
  } catch {
    return []
  }
}

function floatingPopoverAlignEnd(popover) {
  const anchor = floatingPopoverAnchor(popover)
  return Boolean(anchor?.matches(".ui-popover-align-end, .ui-dropdown-align-end"))
}

function positionFloatingPopover(popover) {
  if (!(popover instanceof HTMLElement) || !popover.matches(FLOATING_POPOVER_SELECTOR)) return
  const trigger = floatingPopoverTrigger(popover)
  if (!trigger) return
  const margin = FLOATING_POPOVER_MARGIN
  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const viewportHeight = document.documentElement.clientHeight || window.innerHeight
  const rect = trigger.getBoundingClientRect()
  const menu = popover.matches(FLOATING_MENU_SELECTOR)
  const combobox = popover.matches(COMBOBOX_PANEL_SELECTOR)
  const maxWidth = Math.max(0, viewportWidth - margin * 2)
  if (combobox) {
    popover.style.maxInlineSize = Math.round(maxWidth) + "px"
    popover.style.inlineSize = Math.round(Math.min(rect.width, maxWidth)) + "px"
  } else {
    popover.style.maxInlineSize = menu
      ? "min(20rem, " + Math.round(maxWidth) + "px)"
      : Math.round(maxWidth) + "px"
  }
  const width = Math.min(popover.offsetWidth, maxWidth)
  const maxHeight = Math.max(0, viewportHeight - margin * 2)
  const height = Math.min(popover.scrollHeight, maxHeight)
  const belowTop = rect.bottom + margin
  const belowSpace = Math.max(0, viewportHeight - belowTop - margin)
  const aboveSpace = Math.max(0, rect.top - margin * 2)
  let top = belowTop
  let space = belowSpace
  if (height > belowSpace) {
    if (height <= aboveSpace) {
      space = aboveSpace
      top = rect.top - margin - height
    } else if (aboveSpace > belowSpace) {
      space = aboveSpace
      top = margin
    }
  }
  if (space < 0) space = 0
  const preferredLeft = floatingPopoverAlignEnd(popover) ? rect.right - width : rect.left
  const left = Math.max(margin, Math.min(preferredLeft, viewportWidth - margin - width))
  popover.style.margin = "0"
  popover.style.position = "fixed"
  popover.style.inset = "auto"
  popover.style.top = Math.round(top) + "px"
  popover.style.left = Math.round(left) + "px"
  popover.style.maxBlockSize = Math.round(space) + "px"
}

let floatingPopoverFrame = 0

function positionOpenFloatingPopovers() {
  if (floatingPopoverFrame) return
  floatingPopoverFrame = window.requestAnimationFrame(() => {
    floatingPopoverFrame = 0
    openFloatingPopovers().forEach(positionFloatingPopover)
  })
}

function floatingMenuForTrigger(trigger) {
  const id = trigger?.getAttribute("commandfor")
  if (!id) return null
  const menu = document.getElementById(id)
  return menu instanceof HTMLElement && menu.matches(FLOATING_MENU_SELECTOR) ? menu : null
}

function floatingMenuItems(menu) {
  return [...menu.querySelectorAll('[role="menuitem"]:not([aria-disabled="true"])')].filter(
    (item) => item instanceof HTMLElement,
  )
}

function focusFloatingMenuItem(menu, index) {
  const items = floatingMenuItems(menu)
  if (items.length === 0) return false
  items[(index + items.length) % items.length].focus()
  return true
}

function closeFloatingPopover(popover) {
  const trigger = floatingPopoverTrigger(popover)
  if (typeof popover.hidePopover === "function" && popoverOpen(popover)) popover.hidePopover()
  trigger?.focus()
}

function initFloatingPopovers() {
  document.addEventListener(
    "toggle",
    (event) => {
      const popover = event.target
      if (!(popover instanceof HTMLElement) || !popover.matches(FLOATING_POPOVER_SELECTOR)) return
      const trigger = floatingPopoverTrigger(popover)
      if (trigger) trigger.setAttribute("aria-expanded", event.newState === "open" ? "true" : "false")
      if (event.newState === "open") positionFloatingPopover(popover)
    },
    true,
  )

  document.addEventListener("keydown", (event) => {
    if (event.defaultPrevented) return
    const target = event.target
    if (!(target instanceof Element)) return
    const trigger = target.closest("[commandfor]")
    if (trigger) {
      const menu = floatingMenuForTrigger(trigger)
      if (!menu || !popoverOpen(menu)) return
      if (event.key === "ArrowDown") {
        event.preventDefault()
        focusFloatingMenuItem(menu, 0)
      } else if (event.key === "ArrowUp") {
        event.preventDefault()
        focusFloatingMenuItem(menu, -1)
      }
      return
    }
    const menu = target.closest(FLOATING_MENU_SELECTOR)
    if (menu) {
      const items = floatingMenuItems(menu)
      const current = items.indexOf(target.closest('[role="menuitem"]'))
      switch (event.key) {
        case "ArrowDown":
          event.preventDefault()
          focusFloatingMenuItem(menu, current < 0 ? 0 : current + 1)
          break
        case "ArrowUp":
          event.preventDefault()
          focusFloatingMenuItem(menu, current < 0 ? -1 : current - 1)
          break
        case "Home":
          event.preventDefault()
          focusFloatingMenuItem(menu, 0)
          break
        case "End":
          event.preventDefault()
          focusFloatingMenuItem(menu, items.length - 1)
          break
        case "Escape":
          event.preventDefault()
          closeFloatingPopover(menu)
          break
      }
      return
    }
    const popover = target.closest(".ui-popover")
    if (popover && event.key === "Escape") {
      event.preventDefault()
      closeFloatingPopover(popover)
    }
  })

  document.addEventListener("click", (event) => {
    const target = event.target
    if (!(target instanceof Element)) return
    const closeTrigger = target.closest('[command="hide-popover"][commandfor]')
    if (closeTrigger) {
      const popover = document.getElementById(closeTrigger.getAttribute("commandfor") || "")
      if (popover instanceof HTMLElement && popover.matches(FLOATING_POPOVER_SELECTOR)) {
        const trigger = floatingPopoverTrigger(popover)
        window.setTimeout(() => trigger?.focus(), 0)
      }
      return
    }
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
    const item = target.closest(FLOATING_MENU_SELECTOR + ' [role="menuitem"]')
    if (!item || item.getAttribute("aria-disabled") === "true") return
    const menu = item.closest(FLOATING_MENU_SELECTOR)
    if (!menu || !popoverOpen(menu)) return
    const trigger = floatingPopoverTrigger(menu)
    if (typeof menu.hidePopover === "function") menu.hidePopover()
    window.setTimeout(() => trigger?.focus(), 0)
  })

  window.addEventListener("resize", positionOpenFloatingPopovers, { passive: true })
  window.addEventListener(
    "scroll",
    (event) => {
      if (event.target instanceof Element && event.target.matches(FLOATING_POPOVER_SELECTOR)) return
      positionOpenFloatingPopovers()
    },
    { capture: true, passive: true },
  )
  document.addEventListener("htmx:after:swap", positionOpenFloatingPopovers)
  document.addEventListener("htmx:after:process", positionOpenFloatingPopovers)
}

const RESOURCE_SELECTOR = ".ui-block-resource"
const RESOURCE_ROW_CHECKBOX = '.ui-block-table-select input[type="checkbox"][form]'
const RESOURCE_BULK = "[data-ui-resource-bulk]"
const RESOURCE_COUNT = "[data-ui-resource-bulk-count]"
const RESOURCE_CLEAR = "[data-ui-resource-clear]"

function resourceRoots(root = document) {
  if (root instanceof Element && root.matches(RESOURCE_SELECTOR)) return [root]
  return [...(root.querySelectorAll?.(RESOURCE_SELECTOR) ?? [])]
}

function resourceRowCheckboxes(resource) {
  return [...resource.querySelectorAll(RESOURCE_ROW_CHECKBOX)]
}

function syncResourceBulk(resource) {
  if (!(resource instanceof Element)) return
  const count = resourceRowCheckboxes(resource).filter((box) => box.checked).length
  const bar = resource.querySelector(RESOURCE_BULK)
  if (bar instanceof HTMLElement) bar.hidden = count === 0
  const label = resource.querySelector(RESOURCE_COUNT)
  if (label) label.textContent = `${count} selected`
  bar?.querySelectorAll("button[name][value]").forEach((button) => {
    if (button instanceof HTMLButtonElement) button.disabled = count === 0
  })
}

function syncAllResourceBulk(root = document) {
  for (const resource of resourceRoots(root)) syncResourceBulk(resource)
}

function initResourceBulk() {
  syncAllResourceBulk()
  document.addEventListener("change", (event) => {
    const input = event.target
    if (!(input instanceof HTMLInputElement) || !input.matches(RESOURCE_ROW_CHECKBOX)) return
    syncResourceBulk(input.closest(RESOURCE_SELECTOR))
  })
  document.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest(RESOURCE_CLEAR) : null
    if (!button) return
    const resource = button.closest(RESOURCE_SELECTOR)
    if (!resource) return
    resourceRowCheckboxes(resource).forEach((box) => {
      if (box instanceof HTMLInputElement) box.checked = false
    })
    syncResourceBulk(resource)
  })
  document.addEventListener("htmx:after:swap", () => syncAllResourceBulk())
  document.addEventListener("htmx:after:process", () => syncAllResourceBulk())
}

function comboboxRoot(el) {
  return el instanceof Element ? el.closest(COMBOBOX_SELECTOR) : null
}

function comboboxTrigger(root) {
  const trigger = root?.querySelector(":scope > .ui-combobox-trigger")
  return trigger instanceof HTMLElement ? trigger : null
}

function comboboxPanel(root) {
  const id = comboboxTrigger(root)?.getAttribute("commandfor")
  const panel = id ? document.getElementById(id) : root?.querySelector(COMBOBOX_PANEL_SELECTOR)
  return panel instanceof HTMLElement && panel.matches(COMBOBOX_PANEL_SELECTOR) ? panel : null
}

function comboboxSearch(root) {
  const search = root?.querySelector(".ui-combobox-search")
  return search instanceof HTMLInputElement ? search : null
}

function comboboxOptions(root) {
  return [...(root?.querySelectorAll(".ui-combobox-option") ?? [])].filter(
    (option) => option instanceof HTMLElement,
  )
}

function comboboxVisibleEnabledOptions(root) {
  return comboboxOptions(root).filter(
    (option) => !option.hidden && option.getAttribute("aria-disabled") !== "true",
  )
}

function comboboxActiveOption(root) {
  const active = root?.querySelector(".ui-combobox-option-active")
  return active instanceof HTMLElement ? active : null
}

function setComboboxActive(root, option) {
  comboboxOptions(root).forEach((item) => item.classList.remove("ui-combobox-option-active"))
  const search = comboboxSearch(root)
  if (option instanceof HTMLElement) {
    option.classList.add("ui-combobox-option-active")
    search?.setAttribute("aria-activedescendant", option.id)
    option.scrollIntoView?.({ block: "nearest" })
  } else {
    search?.removeAttribute("aria-activedescendant")
  }
}

function resetCombobox(root) {
  const search = comboboxSearch(root)
  if (search) search.value = ""
  const options = comboboxOptions(root)
  options.forEach((option) => {
    option.hidden = false
    option.classList.remove("ui-combobox-option-active")
  })
  const empty = root.querySelector(".ui-combobox-empty")
  if (empty instanceof HTMLElement) empty.hidden = options.length > 0
  const selected = options.find(
    (option) => option.getAttribute("aria-selected") === "true" && option.getAttribute("aria-disabled") !== "true",
  )
  setComboboxActive(root, selected ?? null)
}

function filterCombobox(root) {
  const search = comboboxSearch(root)
  const query = (search?.value ?? "").trim().toLowerCase()
  const options = comboboxOptions(root)
  let visible = 0
  for (const option of options) {
    const label = (option.dataset.label ?? option.textContent ?? "").toLowerCase()
    const value = (option.dataset.value ?? "").toLowerCase()
    const matches = query === "" || label.includes(query) || value.includes(query)
    option.hidden = !matches
    if (matches) visible += 1
  }
  const empty = root.querySelector(".ui-combobox-empty")
  if (empty instanceof HTMLElement) empty.hidden = visible > 0
  const first = query === "" ? null : (comboboxVisibleEnabledOptions(root)[0] ?? null)
  setComboboxActive(root, first)
}

function selectComboboxOption(root, option) {
  if (!(option instanceof HTMLElement) || option.getAttribute("aria-disabled") === "true") return
  comboboxOptions(root).forEach((item) => {
    item.setAttribute("aria-selected", item === option ? "true" : "false")
  })
  const value = option.dataset.value ?? ""
  const input = root.querySelector(".ui-combobox-value")
  if (input instanceof HTMLInputElement) input.value = value
  const label = root.querySelector(".ui-combobox-trigger-label")
  if (label instanceof HTMLElement) {
    label.textContent = option.dataset.label ?? option.textContent?.trim() ?? ""
    label.classList.remove("ui-combobox-placeholder")
  }
  const trigger = comboboxTrigger(root)
  const panel = comboboxPanel(root)
  if (panel && popoverOpen(panel) && typeof panel.hidePopover === "function") panel.hidePopover()
  trigger?.focus()
}

function initComboboxes() {
  document.addEventListener(
    "toggle",
    (event) => {
      const panel = event.target
      if (!(panel instanceof HTMLElement) || !panel.matches(COMBOBOX_PANEL_SELECTOR)) return
      const root = comboboxRoot(panel)
      if (!root) return
      const open = event.newState === "open"
      const search = comboboxSearch(root)
      if (search) search.setAttribute("aria-expanded", String(open))
      if (!open) return
      resetCombobox(root)
      search?.focus()
    },
    true,
  )

  document.addEventListener("keydown", (event) => {
    if (event.defaultPrevented) return
    const target = event.target
    if (!(target instanceof Element)) return
    const trigger = target.closest(".ui-combobox-trigger")
    if (trigger) {
      if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return
      const root = comboboxRoot(trigger)
      if (!root) return
      event.preventDefault()
      const panel = comboboxPanel(root)
      if (panel && popoverOpen(panel)) {
        comboboxSearch(root)?.focus()
      } else {
        trigger.click()
      }
      return
    }
    const search = target.closest(".ui-combobox-search")
    if (!search) return
    const root = comboboxRoot(search)
    if (!root) return
    const options = comboboxVisibleEnabledOptions(root)
    switch (event.key) {
      case "ArrowDown": {
        event.preventDefault()
        if (options.length === 0) return
        const current = options.indexOf(comboboxActiveOption(root))
        setComboboxActive(root, options[current < 0 ? 0 : Math.min(current + 1, options.length - 1)])
        break
      }
      case "ArrowUp": {
        event.preventDefault()
        if (options.length === 0) return
        const current = options.indexOf(comboboxActiveOption(root))
        setComboboxActive(root, options[current < 0 ? options.length - 1 : Math.max(current - 1, 0)])
        break
      }
      case "Home": {
        event.preventDefault()
        if (options[0]) setComboboxActive(root, options[0])
        break
      }
      case "End": {
        event.preventDefault()
        if (options.length > 0) setComboboxActive(root, options[options.length - 1])
        break
      }
      case "Enter": {
        event.preventDefault()
        const active = comboboxActiveOption(root)
        if (active) selectComboboxOption(root, active)
        break
      }
      case "Escape": {
        event.preventDefault()
        event.stopPropagation()
        const panel = comboboxPanel(root)
        if (panel && popoverOpen(panel) && typeof panel.hidePopover === "function") panel.hidePopover()
        comboboxTrigger(root)?.focus()
        break
      }
    }
  })

  document.addEventListener("input", (event) => {
    const search = event.target
    if (!(search instanceof HTMLInputElement) || !search.matches(".ui-combobox-search")) return
    const root = comboboxRoot(search)
    if (root) filterCombobox(root)
  })

  document.addEventListener(
    "mousedown",
    (event) => {
      const option = event.target instanceof Element ? event.target.closest(".ui-combobox-option") : null
      if (option) event.preventDefault()
    },
    true,
  )

  document.addEventListener("click", (event) => {
    const target = event.target
    if (!(target instanceof Element)) return
    const option = target.closest(".ui-combobox-option")
    if (!option) return
    const root = comboboxRoot(option)
    if (root) selectComboboxOption(root, option)
  })

  document.addEventListener("focusout", (event) => {
    const root = comboboxRoot(event.target)
    if (!root) return
    const next = event.relatedTarget
    if (next instanceof Node && root.contains(next)) return
    window.setTimeout(() => {
      if (!root.isConnected || root.contains(document.activeElement)) return
      const panel = comboboxPanel(root)
      if (panel && popoverOpen(panel) && typeof panel.hidePopover === "function") panel.hidePopover()
    }, 0)
  })
}

const RESIZABLE_SELECTOR = ".ui-resizable"
const RESIZABLE_HANDLE_SELECTOR = ".ui-resizable-handle"
const RESIZABLE_STEP = 2
const RESIZABLE_STEP_LARGE = 10
let resizableDrag = null

function resizableRoot(el) {
  return el instanceof Element ? el.closest(RESIZABLE_SELECTOR) : null
}

function resizablePanels(root) {
  return [...root.querySelectorAll(":scope > .ui-resizable-panel")].filter(
    (panel) => panel instanceof HTMLElement,
  )
}

function resizableHandles(root) {
  return [...root.querySelectorAll(":scope > .ui-resizable-handle")].filter(
    (handle) => handle instanceof HTMLElement,
  )
}

function resizableSize(panel) {
  const value = parseFloat(getComputedStyle(panel).getPropertyValue("--ui-resizable-size"))
  return Number.isFinite(value) && value > 0 ? value : 1
}

function resizableBounds(panel) {
  const min = parseFloat(panel.getAttribute("data-ui-resizable-min") ?? "0")
  const max = parseFloat(panel.getAttribute("data-ui-resizable-max") ?? "100")
  return {
    min: Number.isFinite(min) ? Math.max(0, Math.min(100, min)) : 0,
    max: Number.isFinite(max) ? Math.max(0, Math.min(100, max)) : 100,
  }
}

function resizableClamp(leftPanel, rightPanel, pairTotal, candidate) {
  const left = resizableBounds(leftPanel)
  const right = resizableBounds(rightPanel)
  const low = Math.max(left.min, pairTotal - right.max)
  const high = Math.min(left.max, pairTotal - right.min)
  if (low > high) return Math.max(0, Math.min(pairTotal, candidate))
  return Math.max(low, Math.min(high, candidate))
}

function setResizablePair(root, handleIndex, left, right) {
  const panels = resizablePanels(root)
  const handles = resizableHandles(root)
  const leftPanel = panels[handleIndex]
  const rightPanel = panels[handleIndex + 1]
  if (!leftPanel || !rightPanel) return
  leftPanel.style.setProperty("--ui-resizable-size", String(Math.round(left * 10000) / 10000))
  rightPanel.style.setProperty("--ui-resizable-size", String(Math.round(right * 10000) / 10000))
  const total = panels.reduce((sum, panel) => sum + resizableSize(panel), 0)
  let before = 0
  for (let i = 0; i <= handleIndex && i < panels.length; i++) before += resizableSize(panels[i])
  const handle = handles[handleIndex]
  if (handle) handle.setAttribute("aria-valuenow", String(total > 0 ? Math.round((before / total) * 100) : 0))
}

function resizableAvailable(root, handles, vertical) {
  const rect = root.getBoundingClientRect()
  const handleSpace = handles.reduce((sum, handle) => {
    const box = handle.getBoundingClientRect()
    return sum + (vertical ? box.height : box.width)
  }, 0)
  return Math.max(1, (vertical ? rect.height : rect.width) - handleSpace)
}

function resizablePointerMove(event) {
  const drag = resizableDrag
  if (!drag) return
  const deltaPx = drag.vertical
    ? event.clientY - drag.startY
    : (event.clientX - drag.startX) * (drag.rtl ? -1 : 1)
  const delta = (deltaPx / drag.available) * drag.totalWeight
  const nextLeft = resizableClamp(drag.leftPanel, drag.rightPanel, drag.pairTotal, drag.left + delta)
  setResizablePair(drag.root, drag.index, nextLeft, drag.pairTotal - nextLeft)
}

function resizablePointerEnd(event) {
  const drag = resizableDrag
  if (!drag) return
  resizableDrag = null
  drag.root.classList.remove("ui-resizable-resizing")
  if (event && typeof drag.handle.releasePointerCapture === "function") {
    try {
      if (drag.handle.hasPointerCapture?.(event.pointerId)) drag.handle.releasePointerCapture(event.pointerId)
    } catch {
      // Pointer capture may already be released.
    }
  }
  document.removeEventListener("pointermove", resizablePointerMove)
  document.removeEventListener("pointerup", resizablePointerEnd)
  document.removeEventListener("pointercancel", resizablePointerEnd)
}

function resizableKeyAction(event, vertical, rtl) {
  const step = event.shiftKey ? RESIZABLE_STEP_LARGE : RESIZABLE_STEP
  switch (event.key) {
    case "ArrowRight":
      return vertical ? null : (rtl ? -step : step)
    case "ArrowLeft":
      return vertical ? null : (rtl ? step : -step)
    case "ArrowDown":
      return vertical ? step : null
    case "ArrowUp":
      return vertical ? -step : null
    case "Home":
      return "min"
    case "End":
      return "max"
    default:
      return null
  }
}

function initResizable() {
  document.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || event.defaultPrevented) return
    const handle = event.target instanceof Element ? event.target.closest(RESIZABLE_HANDLE_SELECTOR) : null
    if (!handle) return
    const root = resizableRoot(handle)
    if (!root) return
    const handles = resizableHandles(root)
    const index = handles.indexOf(handle)
    const panels = resizablePanels(root)
    const leftPanel = panels[index]
    const rightPanel = panels[index + 1]
    if (index < 0 || !leftPanel || !rightPanel) return
    const left = resizableSize(leftPanel)
    const right = resizableSize(rightPanel)
    const vertical = root.matches(".ui-resizable-vertical")
    resizableDrag = {
      root,
      handle,
      index,
      leftPanel,
      rightPanel,
      left,
      pairTotal: left + right,
      totalWeight: panels.reduce((sum, panel) => sum + resizableSize(panel), 0),
      available: resizableAvailable(root, handles, vertical),
      vertical,
      rtl: !vertical && getComputedStyle(root).direction === "rtl",
      startX: event.clientX,
      startY: event.clientY,
    }
    event.preventDefault()
    handle.focus({ preventScroll: true })
    root.classList.add("ui-resizable-resizing")
    if (typeof handle.setPointerCapture === "function") {
      try {
        handle.setPointerCapture(event.pointerId)
      } catch {
        // Pointer capture is optional; document listeners still track the drag.
      }
    }
    document.addEventListener("pointermove", resizablePointerMove)
    document.addEventListener("pointerup", resizablePointerEnd)
    document.addEventListener("pointercancel", resizablePointerEnd)
  })

  document.addEventListener("keydown", (event) => {
    if (event.defaultPrevented) return
    const handle = event.target instanceof Element ? event.target.closest(RESIZABLE_HANDLE_SELECTOR) : null
    if (!handle) return
    const root = resizableRoot(handle)
    if (!root) return
    const vertical = root.matches(".ui-resizable-vertical")
    const rtl = !vertical && getComputedStyle(root).direction === "rtl"
    const action = resizableKeyAction(event, vertical, rtl)
    if (action === null) return
    const handles = resizableHandles(root)
    const index = handles.indexOf(handle)
    const panels = resizablePanels(root)
    const leftPanel = panels[index]
    const rightPanel = panels[index + 1]
    if (index < 0 || !leftPanel || !rightPanel) return
    event.preventDefault()
    const left = resizableSize(leftPanel)
    const right = resizableSize(rightPanel)
    const pairTotal = left + right
    const totalWeight = panels.reduce((sum, panel) => sum + resizableSize(panel), 0)
    const candidate =
      action === "min"
        ? -Infinity
        : action === "max"
          ? Infinity
          : left + action * (totalWeight / 100)
    const nextLeft = resizableClamp(leftPanel, rightPanel, pairTotal, candidate)
    setResizablePair(root, index, nextLeft, pairTotal - nextLeft)
  })
}

const TABLE_COLUMNS_LINK_SELECTOR = "a[data-ui-table-columns-toggle]"
let tableColumnsFocusID = ""

function initTableColumnsFocus() {
  document.addEventListener("htmx:before:request", (event) => {
    const target = event.target
    const link = target instanceof Element ? target.closest(TABLE_COLUMNS_LINK_SELECTOR) : null
    const table = link?.closest(".ui-block-table")
    tableColumnsFocusID = table?.id ? table.id + "-columns-toggle" : ""
  })
  document.addEventListener("htmx:after:swap", () => {
    const id = tableColumnsFocusID
    tableColumnsFocusID = ""
    if (!id || document.activeElement !== document.body) return
    document.getElementById(id)?.focus()
  })
  document.addEventListener("htmx:error", () => {
    tableColumnsFocusID = ""
  })
  document.addEventListener("htmx:response:error", () => {
    tableColumnsFocusID = ""
  })
}

initToasts()
initCheckbox()
initRangeOutput()
initSwapHooks()
initInvokerFallback()
initBusy()
initTooltipAccessibility()
initSidebarRail()
initSidebarPopovers()
initTableColumnsFocus()
initFloatingPopovers()
initComboboxes()
initResizable()
initResourceBulk()
