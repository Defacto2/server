/**
 * @module uploader-advanced
 * This module provides functions for handling file uploads advanced UI.
 */
import {
  formatPaste,
  getElmById,
  validYear,
  validMonth,
  validDay,
} from './helper.mjs';
import { checkAdvanced as mime } from './uploader-mime.mjs';
import {
  checkDuplicate,
  checkErrors,
  checkSize,
  checkDay,
  checkMonth,
  checkYear,
  checkValue,
  hiddenDetails,
  submitError,
  resetInput,
} from './uploader.mjs';

export default submit;

const formId = `uploader-advanced-form`,
  invalid = 'is-invalid',
  none = 'd-none',
  linkedBorder = 'border-primary',
  missingClasses = ['border-primary', 'border-2', 'bg-primary-subtle'];

const form = getElmById(formId),
  alert = getElmById('uploader-advanced-alert'),
  category = getElmById('uploader-advanced-category'),
  classification = getElmById('uploader-advanced-classification-help'),
  day = getElmById('uploader-advanced-day'),
  fileInput = getElmById('uploader-advanced-file'),
  lastMod = getElmById('uploader-advanced-last-modified'),
  list1 = getElmById('uploader-advanced-list-1'),
  list2 = getElmById('uploader-advanced-list-2'),
  magic = getElmById('uploader-advanced-magic'),
  month = getElmById('uploader-advanced-month'),
  os = getElmById('uploader-advanced-operating-system'),
  releaser1 = getElmById('uploader-advanced-releaser-1'),
  releaser2 = getElmById('uploader-advanced-releaser-2'),
  results = getElmById('uploader-advanced-results'),
  title = getElmById('uploader-advanced-title'),
  year = getElmById('uploader-advanced-year'),
  creator1 = getElmById('uploader-advanced-text-writer'),
  creator2 = getElmById('uploader-advanced-credit-ill'),
  creator3 = getElmById('uploader-advanced-credit-prog'),
  creator4 = getElmById('uploader-advanced-credit-audio');

form.addEventListener('reset', resetValues);

// Also handle reset button click explicitly
const resetButton = document.getElementById('uploader-advanced-reset');
if (resetButton) {
  resetButton.addEventListener('click', resetValues);
}

fileInput.addEventListener('change', checkFile);
title.addEventListener('paste', formatPaste);
releaser1.addEventListener('input', checkValue);
year.addEventListener('input', checkYear);
month.addEventListener('input', checkMonth);
day.addEventListener('input', checkDay);
category.addEventListener('change', checkValue);
category.addEventListener('change', highlightMissingSelect);
category.addEventListener('focus', clearSelectTint);
category.addEventListener('blur', highlightMissingSelect);
os.addEventListener('change', checkValue);
os.addEventListener('change', highlightMissingSelect);
os.addEventListener('focus', clearSelectTint);
os.addEventListener('blur', highlightMissingSelect);

function clearSelectTint(event) {
  event.currentTarget.classList.remove('bg-primary-subtle');
}

function highlightMissingSelect() {
  const hasOS = os.value !== '';
  const hasCategory = category.value !== '';
  const oneSelected = hasOS !== hasCategory;

  os.classList.toggle(linkedBorder, oneSelected && hasOS);
  category.classList.toggle(linkedBorder, oneSelected && hasCategory);
  for (const cls of missingClasses) {
    os.classList.toggle(cls, oneSelected && !hasOS);
    category.classList.toggle(cls, oneSelected && !hasCategory);
  }
}

/**
 * After performing input validations this submits the form when the specified element is clicked.
 * @param {string} elementId - The ID of the element that triggers the form submission, e.g. a button element type.
 */
export function submit(elementId) {
  const element = getElmById(elementId);
  element.addEventListener('click', function (event) {
    let pass = true;
    if (releaser1.value == '') {
      releaser1.classList.add(invalid);
      pass = false;
    }
    if (validYear(year.value) == false) {
      year.classList.add(invalid);
      pass = false;
    }
    if (validMonth(month.value) == false) {
      month.classList.add(invalid);
      pass = false;
    }
    if (validDay(day.value) == false) {
      day.classList.add(invalid);
      pass = false;
    }
    if (month.value != '' && year.value == '') {
      year.classList.add(invalid);
      pass = false;
    }
    if (day.value != '' && month.value == '') {
      month.classList.add(invalid);
      pass = false;
    }
    if (day.value != '' && year.value == '') {
      year.classList.add(invalid);
      pass = false;
    }
    if (fileInput.value == '') {
      fileInput.classList.add(invalid);
      pass = false;
    }
    if (os.value == '') {
      os.classList.add(invalid);
      pass = false;
    }
    if (category.value == '') {
      category.classList.add(invalid);
      pass = false;
    }
    if (pass == false) {
      event.preventDefault();
      return submitError(alert, results);
    }
    resetForm();
    results.innerText = '...';
    results.classList.remove(none);
  });
}

async function checkFile() {
  resetInput(fileInput, alert, results);
  const file1 = this.files[0];
  if (!file1) {
    return;
  }
  const sizeErr = checkSize(file1);
  const mimeErr = checkMime(file1);
  checkErrors([sizeErr, mimeErr], alert, fileInput, results);
  const isDuplicate =
    sizeErr === ''
      ? await checkDuplicate(file1, alert, fileInput, results)
      : false;
  try {
    hiddenDetails(file1, lastMod, magic);
  } catch (e) {
    console.error('Error in hiddenDetails:', e);
    // Continue even if hiddenDetails fails
  }
  if (sizeErr === '' && mimeErr === '' && !isDuplicate) {
    document
      .getElementById('uploader-advanced-submit')
      .focus({ focusVisible: true });
  }
}

function checkMime(file) {
  if (mime(file.type)) {
    return `The chosen file mime type ${file.type} might not be suitable for an upload.`;
  }
  return ``;
}

function resetValues() {
  lastMod.value = '';
  magic.value = '';
  title.value = '';
  releaser1.value = '';
  releaser2.value = '';
  year.value = '';
  month.value = '';
  day.value = '';
  creator1.value = '';
  creator2.value = '';
  creator3.value = '';
  creator4.value = '';
  os.value = '';
  category.value = '';
  fileInput.value = '';
  resetForm();
}

function resetForm() {
  list1.innerHTML = '';
  list2.innerHTML = '';
  results.innerHTML = '';
  classification.innerHTML = '';
  results.classList.add(none);
  alert.innerText = '';
  alert.classList.add(none);
  year.classList.remove(invalid);
  month.classList.remove(invalid);
  day.classList.remove(invalid);
  releaser1.classList.remove(invalid);
  fileInput.classList.remove(invalid);
  os.classList.remove(invalid, linkedBorder, ...missingClasses);
  category.classList.remove(invalid, linkedBorder, ...missingClasses);
}
