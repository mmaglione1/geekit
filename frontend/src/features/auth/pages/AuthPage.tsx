import styles from './AuthPage.module.css';
import vinilo from '../../../assets/vinilo.png';

import {useRef, useState} from 'react';
import gsap from 'gsap';
import { useGSAP } from '@gsap/react';

export function AuthPage() {

  const [mode, setMode] = useState<'login' | 'register'>('login');
  const viniloWrapperRef = useRef<HTMLDivElement>(null);
  const viniloSpinRef = useRef<HTMLImageElement>(null);

  const loginRef = useRef<HTMLDivElement>(null);
  const registerRef = useRef<HTMLDivElement>(null);

  const [showLoginPass, setShowLoginPass] = useState(false);

  const [isVinylLoaded, setIsVinylLoaded] = useState(false);

  //Gsap que anima el giro del vinilo
  useGSAP(() => {
    if (!viniloSpinRef.current) return;

    gsap.to(viniloSpinRef.current, {
      rotation: 360,
      duration: 8,   // segundos por vuelta
      repeat: -1,    // -1 = infinito
      ease: 'none',  // velocidad constante, como un tocadiscos real
    });
  });

  //Gsap para animar la transicion entre login y register
  useGSAP(() => {
    if (!viniloWrapperRef.current) return;

    // Giro
    gsap.to(viniloWrapperRef.current, {
      left: mode === 'login' ? '60%' : '25%',
      xPercent: -30,
      rotation: mode === 'login' ? 0 : -360,
      duration: 0.7,
      ease: 'power3.out',
    })
    
    // Desplazamientos
    gsap.to(loginRef.current, {
      opacity: mode === 'login' ? 1 : 0,
      x: mode === 'login' ? 0 : -100,
      duration: 0.7,
      ease: 'power3.out',
    });

    gsap.to(registerRef.current, {
      opacity: mode === 'register' ? 1 : 0,
      x: mode === 'register' ? 0 : 100,
      duration: 0.7,
      ease: 'power3.out',
    });
  }, [mode]);

  return (
    <main className={styles.page}>
      {/* Vinilo */}
      <div ref={viniloWrapperRef} className={styles.viniloWrapper}>
        {!isVinylLoaded && <div className={styles.spinner} />}
        <img ref={viniloSpinRef} src={vinilo} alt="Vinilo"
        onLoad={() => setIsVinylLoaded(true)}
        className={`${styles.vinilo} ${isVinylLoaded ? styles.viniloVisible : styles.viniloHidden}`} />
      </div>

      {/* Box Login */}
      <div className={styles.loginBox} ref={loginRef}>
        <h1 style={{fontSize: 'clamp(1.9rem, 3vw, 3rem)'}}>Ingresa a tu cuenta</h1>
        <p className={styles.subt}
          style={{
            marginTop: '20px', 
          }}>Correo electrónico</p>
        <input type="email" placeholder="Correo electrónico" className={styles.campos}/>
        <p className={styles.subt}>Contraseña</p>
        <div className={styles.passwordWrapper}>
          <input
            type={showLoginPass ? 'text' : 'password'}
            placeholder="Contraseña"
            className={`${styles.campos} ${styles.passwordInput}`}
          />
          <button
            type="button"
            className={styles.togglePassBtn}
            onClick={() => setShowLoginPass((prev) => !prev)}
          >
            {showLoginPass ? 'Ocultar' : 'Ver'}
          </button>
        </div>
        <p style={{
            marginTop: '0px', 
            fontSize: '14px',
          }}>¿Todavía no tienes cuenta? 
          <button type="button" className={styles.link} onClick={() => setMode('register')}>
            Registrate
          </button></p>
          <button type="button" className={styles.btn}>Iniciar Sesión</button>
      </div>

      {/* Box Register */}
      <div className={styles.registerBox} ref={registerRef}>
        <h1 style={{fontSize: 'clamp(1.9rem, 3vw, 3rem)'}}>Crea una cuenta</h1>
        <div>
          <div className={styles.nameWrapper}>
            <div>
              <p className={styles.subt}>Nombre</p>
              <input type="text" placeholder="Nombre" className={styles.campos} />
            </div>
            <div>
              <p className={styles.subt}>Apellido</p>
              <input type="text" placeholder="Apellido" className={styles.campos} />
            </div>
          </div>
          <p className={styles.subt}>Correo electrónico</p>
          <input type="email" placeholder="Correo electrónico" className={styles.campos} />
          <p className={styles.subt}>Contraseña</p>
          <div className={styles.passwordWrapper}>
            <input
              type={showLoginPass ? 'text' : 'password'}
              placeholder="Contraseña"
              className={`${styles.campos} ${styles.passwordInput}`}
            />
            <button
              type="button"
              className={styles.togglePassBtn}
              onClick={() => setShowLoginPass((prev) => !prev)}
            >
              {showLoginPass ? 'Ocultar' : 'Ver'}
            </button>
          </div>
          <p className={styles.subt}>Confirmar contraseña</p>
          <div className={styles.passwordWrapper}>
            <input
              type={showLoginPass ? 'text' : 'password'}
              placeholder="Confirmar contraseña"
              className={`${styles.campos} ${styles.passwordInput}`}
            />
            <button
              type="button"
              className={styles.togglePassBtn}
              onClick={() => setShowLoginPass((prev) => !prev)}
            >
              {showLoginPass ? 'Ocultar' : 'Ver'}
            </button>
          </div>
          <p style={{
              marginTop: '0px', 
              fontSize: '14px',
            }}>¿Ya tienes una cuenta? 
            <button type="button" className={styles.link}onClick={() => setMode('login')}>
              Inicia sesión
            </button></p>
            <button type="button" className={styles.btn}>Registrarse</button>
        </div>
      </div>
    </main>
  );
}
