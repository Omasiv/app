// Safari runs this in the open page when the user shares it (ADR 0140). It reads, and sends nothing anywhere else.
var ExtensionPreprocessingJS = {
  run: function (parameters) {
    parameters.completionFunction({
      url: document.URL,
      title: document.title,
      text: String(window.getSelection() || ""),
    });
  },
};
