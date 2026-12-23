/**
 * @module uploader-keyboard
 * This module provides keyboard shortcuts for handling file uploads and jump to searches.
 */
import { focusModalById, getModalById } from "./uploader.mjs";
export default keyboardShortcuts;

const pouetModal = focusModalById("uploader-pouet-modal", "pouet-submission");
const demozooModal = focusModalById(
  "uploader-demozoo-modal",
  "demozoo-submission",
);
const introModal = focusModalById(
  "uploader-intro-modal",
  "uploader-intro-file",
);
const trainerModal = focusModalById(
  "uploader-trainer-modal",
  "uploader-trainer-file",
);
const textModal = focusModalById("uploader-text-modal", "uploader-text-file");
const graphicModal = focusModalById(
  "uploader-image-modal",
  "uploader-image-file",
);
const magazineModal = focusModalById(
  "uploader-magazine-modal",
  "uploader-magazine-file",
);
const advancedModal = focusModalById(
  "uploader-advanced-modal",
  "uploader-advanced-file",
);
const shortcutsModal = getModalById("uploader-shortcuts");
const contactModal = getModalById("contact-modal");

const radioHack = document.getElementById("uploader-trainer-gamehack"),
  radioInst = document.getElementById("uploader-trainer-installer"),
  radioDos = document.getElementById("uploader-intro-msdos"),
  radioWin = document.getElementById("uploader-intro-windows");

const bs = "Backspace",
  enter = "Enter",
  bbstro = "b",
  demozoo = "z",
  intro = "c",
  installer = "i",
  trainer = "t",
  nfo = "n",
  photo = "p",
  magazine = "m",
  advanced = "a",
  dos = "d",
  windows = "w",
  releasers = "r",
  files = "f",
  descriptions = "x",
  help = "h";

const codeToKey = {
  KeyB: bbstro,
  KeyZ: demozoo,
  KeyC: intro,
  KeyI: installer,
  KeyT: trainer,
  KeyN: nfo,
  KeyP: photo,
  KeyM: magazine,
  KeyA: advanced,
  KeyD: dos,
  KeyW: windows,
  KeyR: releasers,
  KeyF: files,
  KeyX: descriptions,
  KeyH: help,
  Digit1: "1",
  Digit2: "2",
  Digit3: "3",
  Digit4: "4",
  Digit5: "5",
  Digit6: "6",
  Digit7: "7",
  Digit8: "8",
  Digit9: "9",
  Numpad1: "1",
  Numpad2: "2",
  Numpad3: "3",
  Numpad4: "4",
  Numpad5: "5",
  Numpad6: "6",
  Numpad7: "7",
  Numpad8: "8",
  Numpad9: "9",
};

/**
 * Binds keyboard shortcuts to specific actions.
 *
 * Key values for keyboard events:
 * https://developer.mozilla.org/en-US/docs/Web/API/UI_Events/Keyboard_event_key_values
 *
 */
export function keyboardShortcuts() {
  document.addEventListener("keydown", function (event) {
    if (!event.ctrlKey || !event.altKey) {
      return;
    }
    // Note: Ubuntu/Mint bind Ctrl+Alt+T (terminal) and some desktops bind Ctrl+Alt+D (show desktop).
    // On macOS, Option remaps event.key to special characters or dead keys, so
    // fall back to the physical key code when event.key does not match.
    if (!runShortcut(event.key, event) && codeToKey[event.code]) {
      runShortcut(codeToKey[event.code], event);
    }
  });
}

function runShortcut(key, event) {
  const gotoRecord = document.getElementById("go-to-the-new-artifact-record");
  const card1 = document.getElementById("artifact-card-link-1");
  const card2 = document.getElementById("artifact-card-link-2");
  const card3 = document.getElementById("artifact-card-link-3");
  const card4 = document.getElementById("artifact-card-link-4");
  const card5 = document.getElementById("artifact-card-link-5");
  const card6 = document.getElementById("artifact-card-link-6");
  const card7 = document.getElementById("artifact-card-link-7");
  const card8 = document.getElementById("artifact-card-link-8");
  const card9 = document.getElementById("artifact-card-link-9");
  switch (key) {
    case "1":
      event.preventDefault();
      if (card1) {
        openNewTab(card1.href);
      }
      return true;
    case "2":
      event.preventDefault();
      if (card2) {
        openNewTab(card2.href);
      }
      return true;
    case "3":
      event.preventDefault();
      if (card3) {
        openNewTab(card3.href);
      }
      return true;
    case "4":
      event.preventDefault();
      if (card4) {
        openNewTab(card4.href);
      }
      return true;
    case "5":
      event.preventDefault();
      if (card5) {
        openNewTab(card5.href);
      }
      return true;
    case "6":
      event.preventDefault();
      if (card6) {
        openNewTab(card6.href);
      }
      return true;
    case "7":
      event.preventDefault();
      if (card7) {
        openNewTab(card7.href);
      }
      return true;
    case "8":
      event.preventDefault();
      if (card8) {
        openNewTab(card8.href);
      }
      return true;
    case "9":
      event.preventDefault();
      if (card9) {
        openNewTab(card9.href);
      }
      return true;
    case bs:
      event.preventDefault();
      demozooModal.hide();
      pouetModal.hide();
      introModal.hide();
      trainerModal.hide();
      textModal.hide();
      graphicModal.hide();
      magazineModal.hide();
      advancedModal.hide();
      shortcutsModal.hide();
      contactModal.hide();
      return true;
    case enter:
      event.preventDefault();
      if (gotoRecord) {
        gotoRecord.click();
      }
      return true;
    case demozoo:
      demozooModal.show();
      return true;
    case windows:
      introModal.show();
      radioWin.checked = true;
      return true;
    case intro:
    case bbstro:
    case dos:
      introModal.show();
      radioDos.checked = true;
      return true;
    case trainer:
      trainerModal.show();
      radioHack.checked = true;
      return true;
    case installer:
      trainerModal.show();
      radioInst.checked = true;
      return true;
    case nfo:
      textModal.show();
      return true;
    case photo:
      graphicModal.show();
      return true;
    case magazine:
      magazineModal.show();
      return true;
    case advanced:
      advancedModal.show();
      return true;
    case releasers:
      event.preventDefault();
      window.location.href = "/search/releaser";
      return true;
    case files:
      event.preventDefault();
      window.location.href = "/search/file";
      return true;
    case descriptions:
      event.preventDefault();
      window.location.href = "/search/desc";
      return true;
    case help:
      event.preventDefault();
      shortcutsModal.toggle();
      return true;
    default:
      return false;
  }
}

function openNewTab(url) {
  const newTab = window.open(url, "_blank");
  newTab.focus();
}
