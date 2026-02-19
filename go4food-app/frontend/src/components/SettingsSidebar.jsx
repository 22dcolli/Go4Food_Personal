function SettingsSidebar({settingsOpen, setSettingsOpen}) {
  return (
    <aside className={`settingsBar ${settingsOpen ? "open" : ""}`}>
      <button onClick={()=> setSettingsOpen(false)} 
      className = "settings-close-button">
        Back
      </button>
      <p style = {{padding: "1rem"}}>Settings</p>
    </aside>
  );
}

export default SettingsSidebar;