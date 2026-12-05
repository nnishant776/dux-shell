import QtQuick

QtObject {
    id: root

    default property list<QtObject> data

    property var pluginService: null
    property string pluginId: ""

    // node.name -> { checked: bool, note: string }. Without `checked` the row gets no chip.
    // Read through bindings: assign a new object to update the picker.
    property var devices: ({})
    property string deviceIcon: "add"
    property string deviceLabel: ""

    signal deviceToggled(var node)

    // node => bool; true leaves the stream out of the Playback list.
    property var hideStream: null

    property string sectionTitle: ""
    property Component section: null
}
