import './PopUp.css';

function PopUp(props) {
    return (props.trigger) ? (
        <div className= "popup">
            <div className={`popup-inner ${props.type}`}>
                <button className={'close-pop' + (props.type === 'prompt' ? ' prompt' : '')} 
                onClick={() => props.setTrigger(false)}>
                    X
                </button>
                {props.children}
            </div>
        </div>
    ) : "";
}

export default PopUp;