import React, { useEffect, useState } from 'react'
import { get, post, put } from '../api'

type Place = {
  id: number; name: string; lat: number; lng: number;
  categories: string[]; priceLevel?: number;
  menuItems?: string[]; allergens?: string[];
  ratingAvg: number; ratingCount: number; distanceKm: number;
  score: number; allergySafe: boolean
}

export default function App() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [profile, setProfile] = useState<{id:number,email:string,allergens:string[]}|null>(null)
  const [pos, setPos] = useState<{lat:number,lng:number}|null>(null)
  const [q, setQ] = useState('')
  const [cats, setCats] = useState('')
  const [priceMax, setPriceMax] = useState<number|''>('')
  const [distanceKmMax, setDistanceKmMax] = useState<number|''>(5)
  const [results, setResults] = useState<Place[]>([])

  useEffect(() => {
    if ('geolocation' in navigator) {
      navigator.geolocation.getCurrentPosition(
        p => setPos({ lat: p.coords.latitude, lng: p.coords.longitude }),
        () => setPos({ lat: 41.3113, lng: -105.5911 }) // fallback (Laramie)
      )
    } else {
      setPos({ lat: 41.3113, lng: -105.5911 })
    }
  }, [])

  async function refreshProfile() {
    try {
      const p = await get<{id:number,email:string,allergens:string[]}>('/user/profile')
      setProfile(p)
    } catch {}
  }

  async function search() {
    if (!pos) return
    const params = new URLSearchParams()
    params.set('lat', String(pos.lat))
    params.set('lng', String(pos.lng))
    if (q) params.set('q', q)
    if (cats) params.set('categories', cats)
    if (priceMax !== '') params.set('priceMax', String(priceMax))
    if (distanceKmMax !== '') params.set('distanceKmMax', String(distanceKmMax))
    const res = await get<Place[]>('/search?' + params.toString())
    setResults(res)
  }

  return (
    <div style={{maxWidth: 1100, margin: '20px auto', padding: 16, fontFamily: 'system-ui, sans-serif'}}>
      <h1>Go4Food</h1>
      <section style={{display:'grid', gridTemplateColumns:'2fr 1fr', gap:16, alignItems:'end'}}>
        <div style={{display:'grid', gridTemplateColumns:'repeat(5, 1fr)', gap:8}}>
          <input placeholder="Dish e.g. milkshake" value={q} onChange={e=>setQ(e.target.value)} />
          <input placeholder="Categories e.g. American,Mexican" value={cats} onChange={e=>setCats(e.target.value)} />
          <input placeholder="Max $ (0-4)" value={priceMax} onChange={e=>setPriceMax(e.target.value===''? '': Number(e.target.value))} />
          <input placeholder="Max km" value={distanceKmMax} onChange={e=>setDistanceKmMax(e.target.value===''? '': Number(e.target.value))} />
          <button onClick={search}>Search</button>
        </div>
        <div style={{display:'flex', gap:8, justifyContent:'flex-end'}}>
          {profile ? (
            <AllergyEditor profile={profile} onSaved={refreshProfile} />
          ) : (
            <Login email={email} setEmail={setEmail} password={password} setPassword={setPassword} onAuthed={refreshProfile} />
          )}
        </div>
      </section>

      <div style={{marginTop:16}}>
        {results.map(p => (
          <div key={p.id} style={{border:'1px solid #ddd', borderRadius:8, padding:12, marginBottom:8, display:'grid', gridTemplateColumns:'1fr auto', gap:8}}>
            <div>
              <div style={{display:'flex', gap:8, alignItems:'center'}}>
                <strong>{p.name}</strong>
                <span title="safety" style={{padding:'2px 6px', borderRadius:6, background:p.allergySafe?'#d1fae5':'#fee2e2', color:p.allergySafe?'#065f46':'#991b1b'}}>
                  {p.allergySafe ? 'Allergy Safe' : 'Allergen Risk'}
                </span>
                <span style={{fontSize:12, color:'#555'}}>Score: {p.score.toFixed(2)}</span>
              </div>
              <div style={{fontSize:13, color:'#444', marginTop:4}}>
                {p.categories.join(' • ')} {p.priceLevel!=null && <> • {'$'.repeat(p.priceLevel||0)}</>}
                {' '}• {p.distanceKm.toFixed(2)} km
                {' '}• ⭐ {p.ratingAvg} ({p.ratingCount})
              </div>
              {p.menuItems?.length ? <div style={{fontSize:12, color:'#666', marginTop:4}}>Menu hints: {p.menuItems.join(', ')}</div> : null}
            </div>
            <div style={{display:'flex', alignItems:'center', gap:8}}>
              <button onClick={()=>alert('Map focus not wired in demo')}>Show on Map</button>
              <button onClick={()=>alert('Details panel placeholder')}>Details</button>
            </div>
          </div>
        ))}
        {!results.length && <div style={{color:'#666'}}>Use the search above to find places.</div>}
      </div>
    </div>
  )
}

function Login(props:{email:string,setEmail:(v:string)=>void,password:string,setPassword:(v:string)=>void,onAuthed:()=>void}){
  const {email,setEmail,password,setPassword,onAuthed} = props
  async function register(){ await post('/auth/register',{email,password}); onAuthed() }
  async function login(){ await post('/auth/login',{email,password}); onAuthed() }
  return (
    <div style={{display:'flex', gap:6}}>
      <input placeholder="email" value={email} onChange={e=>setEmail(e.target.value)} />
      <input placeholder="password" type="password" value={password} onChange={e=>setPassword(e.target.value)} />
      <button onClick={login}>Login</button>
      <button onClick={register}>Register</button>
    </div>
  )
}

function AllergyEditor({profile,onSaved}:{profile:{id:number,email:string,allergens:string[]}, onSaved:()=>void}){
  const [value, setValue] = React.useState(profile.allergens.join(','))
  async function save(){
    const arr = value.split(',').map(s=>s.trim()).filter(Boolean)
    await put('/user/allergens',{allergens:arr})
    onSaved()
  }
  return (
    <div style={{display:'flex', gap:6, alignItems:'center'}}>
      <span>{profile.email}</span>
      <input style={{minWidth: 220}} placeholder="allergens (comma sep)" value={value} onChange={e=>setValue(e.target.value)} />
      <button onClick={save}>Save Allergens</button>
    </div>
  )
}
