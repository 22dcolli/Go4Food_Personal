/* File contains the ListPage, so when we list restaurants */

import SettingsSidebar from "../components/SettingsSidebar";
import Hamburger from "../components/Hamburger";
import { useState } from "react";

function ListPage() {
    const [settingsOpen, setSettingsOpen] = useState(false);
    return (
        <div className="list-page">
            {/*Temporary page to be able to go back and forth*/}
            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
            />
            <button onClick={() => {setSettingsOpen(!settingsOpen)}}
                className={"settings-button"}>
                <Hamburger />
            </button>

            <h1>List of Restaurants Temporary</h1>
        </div>
    );
}

export default ListPage;