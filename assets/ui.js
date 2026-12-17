/**
 * ui.js — the library's only script.
 *
 * It is an ES module loaded by ui.Links (or your own <script type="module">).
 * It does five small things that CSS cannot:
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
 * 5. Handles fallback tooltip dismissal for WCAG 1.4.13: Escape closes a
 *    visible hint until hover and focus leave the tooltip.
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

function initInvokerFallback() {
  if (HAS_INVOKER_COMMANDS) return
  // A pointer press on a trigger light-dismisses its open popover before the
  // click fires. Remember that state so toggle-popover does not reopen it.
  const openOnPress = new WeakSet()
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

function tooltipHint(root) {
  return root.querySelector(TOOLTIP_HINT_SELECTOR)
}

function tooltipFrom(target) {
  return target?.closest?.(TOOLTIP_SELECTOR)
}

function relatedInside(root, event) {
  return event.relatedTarget instanceof Node && root.contains(event.relatedTarget)
}

/*
 * Fallback tooltips meet WCAG 1.4.13: Escape dismisses a showing hint without
 * moving hover or focus, and the dismissed state clears only after both leave
 * the tooltip. Clicking the trigger toggles its popover, which keeps the hint
 * open until it is toggled again or dismissed.
 */
function initTooltipAccessibility() {
  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || event.defaultPrevented) return
    document.querySelectorAll(TOOLTIP_SELECTOR).forEach((root) => {
      const hint = tooltipHint(root)
      const isOpen = popoverOpen(hint)
      const hoverOrFocus = root.matches(":hover, :focus-within")
      if (!hoverOrFocus && !isOpen) return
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
    if (!root.matches(":focus-within")) root.removeAttribute(TOOLTIP_DISMISSED)
  })

  // Focus left the tooltip: clear the dismissal unless the pointer still hovers.
  document.addEventListener("focusout", (event) => {
    const root = tooltipFrom(event.target)
    if (!root || relatedInside(root, event)) return
    if (!root.matches(":hover")) root.removeAttribute(TOOLTIP_DISMISSED)
  })

  document.addEventListener(
    "toggle",
    (event) => {
      const hint = event.target
      if (!(hint instanceof Element) || !hint.matches(".ui-anchor-floating[popover]")) return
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

initToasts()
initCheckbox()
initRangeOutput()
initSwapHooks()
initInvokerFallback()
initBusy()
initTooltipAccessibility()
