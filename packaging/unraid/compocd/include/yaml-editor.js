/* Ace Editor wrapper for the CompoCD page. */
(function (global) {
  'use strict';

  function AceYamlEditor(container, options) {
    options = options || {};
    
    // Ensure Ace is available
    if (!window.ace) {
      console.error('Ace editor not found. Make sure ace.js is loaded.');
      return;
    }

    var editor = ace.edit(container);
    if (options.theme) {
      editor.setTheme(options.theme);
    } else {
      editor.setTheme("ace/theme/monokai");
    }
    editor.session.setMode("ace/mode/yaml");
    
    // Basic configuration to match the UI
    editor.setOptions({
      fontSize: "13px",
      showPrintMargin: false,
      useSoftTabs: true,
      tabSize: 2,
      wrap: true
    });

    // Apply keybinding if requested
    if (options.keybinding) {
      // Ace keybindings are usually loaded via <script> tags.
      // We assume the appropriate keybinding script is already loaded in the page.
      // We can use 'setOption' or similar, but for keybindings, 
      // if the extension is loaded, Ace usually picks it up or 
      // we might need to set the editor's keybinding property if available.
      // However, most Ace keybinding extensions work by adding listeners 
      // to the editor instance itself.
      // In many cases, you can just use:
      editor.setOption("keybinding", options.keybinding);
    }

    // Initial value
    if (options.value) {
      editor.setValue(options.value, -1);
    }

    // Event listeners
    if (options.onChange) {
      editor.on('change', function() {
        options.onChange();
      });
    }

    return {
      render: function() {
        // Ace handles its own rendering
      },
      getValue: function() {
        return editor.getValue();
      },
      setValue: function(value) {
        editor.setValue(value, -1);
      },
      markErrors: function(message) {
        // Clear existing annotations
        editor.getSession().setAnnotations([]);
        
        if (!message) return;

        var annotations = [];
        var re = /line (\d+)/g, m;
        while ((m = re.exec(message)) !== null) {
          var lineNum = parseInt(m[1], 10) - 1; // Ace uses 0-based indexing
          annotations.push({
            row: lineNum,
            column: 0,
            text: message,
            type: 'error'
          });
        }
        editor.getSession().setAnnotations(annotations);
      }
    };
  }

  global.YamlEditor = AceYamlEditor;
})(window);