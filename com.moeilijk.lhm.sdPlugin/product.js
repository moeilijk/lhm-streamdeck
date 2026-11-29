// The product this plugin is built for, for the Property Inspectors. This is
// the one inspector file that differs between lhm-streamdeck and
// hwinfo-streamdeck by design: the pages take their product texts from here.
// pi_utils.js puts them in place when a page loads, before and without a
// connection to the plugin, because the message below is shown exactly when
// the plugin or its sensor source does not answer.
var PRODUCT = {
  // The sensor source as the user knows it.
  name: "Libre Hardware Monitor",
  // Heading above the sensor list.
  sensorsHeading: "Libre Hardware Monitor Sensors",
  // What an inspector shows when the sensor source does not answer, as the
  // html of its message block, per inspector.
  unavailable: {
    reading: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p> The plugin is unable to communicate with Libre Hardware Monitor </p><p>Make sure it's running and the remote web server is enabled</p><p>Quick setup checklist:</p><ol><li>Open Libre Hardware Monitor.</li><li>Go to <strong>Options -&gt; Remote Web Server</strong>.</li><li>Enable <strong>Active</strong>, set port to <strong>8085</strong>, and set <strong>Listen IP</strong> to <strong>0.0.0.0</strong> (recommended) or your local IP.</li><li>Select <strong>Run</strong> to start the server.</li></ol><p> Full setup details: <a class=\"info\" target=\"_blank\" href=\"https://github.com/moeilijk/lhm-streamdeck#libre-hardware-monitor-stream-deck-plugin\"> documentation </a></p>",
    composite: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>The plugin is unable to communicate with Libre Hardware Monitor.</p><p>Make sure it's running and the remote web server is enabled on port 8085.</p>",
    derived: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>The plugin is unable to communicate with Libre Hardware Monitor.</p><p>Make sure it's running and the remote web server is enabled on port 8085.</p>",
    dial: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>Make sure Libre Hardware Monitor is running and its remote web server is enabled.</p>",
  },
};
